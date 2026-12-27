package main

// Reading wowauctions.net: ordinary web pages only, one at a time. Every page carries its data as JSON (__NEXT_DATA__).
// Their data address (api.wowauctions.net) tells programs to stay out, so it is never asked.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const agent = "WoWMobileCompanion/" + version + " (World of Warcraft addon companion; a few pages an hour)"

type site struct {
	base   string
	client *http.Client
	rules  []string // what robots.txt keeps from us
	ruled  time.Time
}

// blocked: the site doesn't want us now. wait: how long it asks for.
type blocked struct {
	why  string
	wait time.Duration
}

func (b *blocked) Error() string { return b.why }

var errGone = errors.New("no such page")

func newSite(base string) *site {
	home, _ := url.Parse(base)
	return &site{base: base, client: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Host != home.Host || r.URL.Scheme != home.Scheme || len(via) > 3 {
			return errors.New("the site sent us to another address")
		}
		return nil
	}}}
}

func (s *site) get(path string) ([]byte, error) {
	req, err := http.NewRequest("GET", s.base+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", agent)
	res, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == 404:
		return nil, errGone
	case res.StatusCode == 403 || res.StatusCode == 429 || res.StatusCode == 503 || res.Header.Get("Cf-Mitigated") != "":
		wait := 6 * time.Hour
		if n, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && time.Duration(n)*time.Second > wait {
			wait = min(time.Duration(n)*time.Second, 7*24*time.Hour)
		}
		return nil, &blocked{fmt.Sprintf("the site turned us away (%d)", res.StatusCode), wait}
	case res.StatusCode != 200:
		return nil, fmt.Errorf("the site answered %d", res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, 4<<20))
}

// robots.txt, once a day: the rules for everyone, or for us by name
func (s *site) allowed(path string) error {
	if time.Since(s.ruled) > 24*time.Hour {
		b, err := s.get("/robots.txt")
		if err != nil && err != errGone {
			return err
		}
		s.rules, s.ruled = robots(string(b)), time.Now()
	}
	for _, r := range s.rules {
		if strings.HasPrefix(path, r) {
			return &blocked{"the site's robots.txt asks programs to stay out", 24 * time.Hour}
		}
	}
	return nil
}

func robots(text string) (no []string) {
	ours, inRules := false, true
	for _, line := range strings.Split(text, "\n") {
		line, _, _ = strings.Cut(line, "#")
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		switch k {
		case "user-agent":
			if inRules {
				ours, inRules = false, false
			}
			if v == "*" || strings.Contains(strings.ToLower(v), "wowmobile") {
				ours = true
			}
		case "disallow":
			inRules = true
			if v, _, _ = strings.Cut(v, "*"); ours && v != "" {
				no = append(no, v)
			}
		case "allow":
			inRules = true
		}
	}
	return no
}

func (s *site) page(path string, into any) error {
	if err := s.allowed(path); err != nil {
		return err
	}
	b, err := s.get(path)
	if err != nil {
		return err
	}
	return props(b, into)
}

func props(html []byte, into any) error {
	i := bytes.Index(html, []byte(`id="__NEXT_DATA__"`))
	if i < 0 {
		return errors.New("the page has changed: its data isn't there")
	}
	html = html[i:]
	a, z := bytes.IndexByte(html, '>'), bytes.Index(html, []byte("</script>"))
	if a < 0 || z < a {
		return errors.New("the page has changed: its data is cut off")
	}
	outer := struct {
		Props struct {
			PageProps json.RawMessage `json:"pageProps"`
		} `json:"props"`
	}{}
	if err := json.Unmarshal(html[a+1:z], &outer); err != nil {
		return fmt.Errorf("the page has changed: %w", err)
	}
	if err := json.Unmarshal(outer.Props.PageProps, into); err != nil {
		return fmt.Errorf("the page has changed: %w", err)
	}
	return nil
}

// what we take from each kind of page (prices in copper)
type listPage struct {
	Browse struct {
		Initial struct {
			Data struct {
				Total int `json:"total"`
				Items []struct {
					ID       int       `json:"item_id"`
					Variant  int       `json:"variant"`
					Name     string    `json:"name"`
					Avg      float64   `json:"avg_price"`
					Min      float64   `json:"min_buyout"`
					Quantity float64   `json:"quantity"`
					Seen     time.Time `json:"seen_at"`
				} `json:"items"`
			} `json:"data"`
		} `json:"initial"`
	} `json:"browse"`
}

type itemPage struct {
	Item struct {
		Info struct {
			Entry int    `json:"entry"`
			Name  string `json:"name"`
		} `json:"item_info"`
	} `json:"item"`
	V2 struct {
		Row *struct {
			Avg      float64   `json:"avg_price"`
			Min      float64   `json:"min_buyout"`
			Quantity float64   `json:"quantity"`
			Seen     time.Time `json:"seen_at"`
			Latest   bool      `json:"in_latest_scan"`
			Sales    *struct {
				PerDay float64 `json:"sold_per_day"`
				Rate   float64 `json:"sell_through_pct"`
			} `json:"sales_7d"`
			Stats *struct {
				D1     *float64 `json:"change_1d_pct"`
				D7     *float64 `json:"change_7d_pct"`
				D30    *float64 `json:"change_30d_pct"`
				Median float64  `json:"median_30d"`
				Low    float64  `json:"min_30d"`
				High   float64  `json:"max_30d"`
			} `json:"stats"`
		} `json:"row"`
	} `json:"v2"`
}

type craftPage struct {
	Initial struct {
		Recipes []struct {
			Cost   *float64 `json:"cost"`
			Profit *float64 `json:"profit"`
			Output struct {
				ID   int    `json:"item_id"`
				Name string `json:"name"`
			} `json:"output"`
			Reagents []struct {
				ID     int    `json:"item_id"`
				Name   string `json:"name"`
				Source string `json:"price_source"`
			} `json:"reagents"`
		} `json:"recipes"`
	} `json:"initial"`
}
