package analytics

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type ClickHouse struct {
	url, user, password string
	client              *http.Client
}

func NewClickHouse(addr, user, password string) *ClickHouse {
	return &ClickHouse{url: addr, user: user, password: password,
		client: &http.Client{Timeout: 5 * time.Second}}
}

func (c *ClickHouse) do(ctx context.Context, params url.Values, body io.Reader) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url+"/?"+params.Encode(), body)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(c.user, c.password)
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err == nil && resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("clickhouse %d: %s", resp.StatusCode, data)
	}
	return data, err
}

func (c *ClickHouse) Insert(ctx context.Context, clicks []Click) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	for _, click := range clicks {
		if err := enc.Encode(click); err != nil {
			return err
		}
	}
	_, err := c.do(ctx, url.Values{"query": {"INSERT INTO analytics.clicks FORMAT JSONEachRow"}}, &buf)
	return err
}

type Stats struct {
	ByDay     []map[string]any `json:"by_day"`
	Referrers []map[string]any `json:"referrers"`
	Devices   []map[string]any `json:"devices"`
}

func (c *ClickHouse) Stats(ctx context.Context, code string) (*Stats, error) {
	const where = ` FROM analytics.clicks
        WHERE code = {code:String} AND ts >= now() - INTERVAL 30 DAY `
	var s Stats
	queries := []struct {
		dst *[]map[string]any
		sql string
	}{
		{&s.ByDay, `SELECT toDate(ts) AS day, uniqExact(event_id) AS clicks,
            uniqExact(ip_hash) AS visitors` + where + `GROUP BY day ORDER BY day`},
		{&s.Referrers, `SELECT referrer, uniqExact(event_id) AS clicks` + where +
			`GROUP BY referrer ORDER BY clicks DESC LIMIT 10`},
		{&s.Devices, `SELECT if(positionCaseInsensitive(user_agent, 'mobi') > 0, 'mobile', 'other') AS device,
            uniqExact(event_id) AS clicks` + where + `GROUP BY device`},
	}
	for _, q := range queries {
		data, err := c.do(ctx, url.Values{
			"param_code": {code},
			"output_format_json_quote_64bit_integers": {"0"},
		}, bytes.NewBufferString(q.sql+" FORMAT JSON"))
		if err != nil {
			return nil, err
		}
		var res struct {
			Data []map[string]any `json:"data"`
		}
		if err := json.Unmarshal(data, &res); err != nil {
			return nil, err
		}
		*q.dst = res.Data
	}
	return &s, nil
}
