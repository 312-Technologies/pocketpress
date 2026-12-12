package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

var (
	ErrStockDisabled = errors.New("Connect the stock photo provider in Integrations first.")
	ErrStock         = errors.New("Pexels request failed. Check your API key and quota, then try again")
)

type Photo struct {
	ID           int64  `json:"id"`
	Alt          string `json:"alt"`
	URL          string `json:"url"`
	Photographer string `json:"photographer"`
	Source       struct {
		Preview string `json:"medium"`
		Large   string `json:"large2x"`
	} `json:"src"`
}

type Results struct {
	Photos []Photo `json:"photos"`
	Total  int     `json:"total_results"`
}

func (s *Service) pexels(ctx context.Context, key, path string, out any) error {
	if key == "" {
		return ErrStockDisabled
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.pexels.com/v1/"+path, nil)
	if err != nil {
		return ErrStock
	}
	req.Header.Set("Authorization", key)
	res, err := s.client.Do(req)
	if err != nil {
		return ErrStock
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(out) != nil {
		return ErrStock
	}
	return nil
}

func (s *Service) ConnectPexels(ctx context.Context, key string) error {
	key = strings.TrimSpace(key)
	if key == "" || len(key) > 1024 || strings.ContainsAny(key, "\r\n") {
		return ErrInvalid
	}
	var result Results
	if err := s.pexels(ctx, key, "curated?per_page=1", &result); err != nil {
		return err
	}
	return s.save(ctx, "pexels", key)
}

func (s *Service) Search(ctx context.Context, query string, page int) (Results, error) {
	var key string
	var result Results
	if err := s.read(ctx, "pexels", &key); err != nil {
		return result, err
	}
	if len(query) > 200 || page < 1 || page > 1000 {
		return result, ErrInvalid
	}
	path := "curated?"
	if query != "" {
		path = "search?query=" + url.QueryEscape(query) + "&"
	}
	err := s.pexels(ctx, key, path+"per_page=12&page="+strconv.Itoa(page), &result)
	return result, err
}

// Resolve the image by numeric ID. Never accept a download URL from a browser.
func (s *Service) Download(ctx context.Context, id int64, limit int64) (Photo, []byte, error) {
	var key string
	var photo Photo
	if id <= 0 {
		return photo, nil, ErrInvalid
	}
	if err := s.read(ctx, "pexels", &key); err != nil {
		return photo, nil, err
	}
	if err := s.pexels(ctx, key, "photos/"+strconv.FormatInt(id, 10), &photo); err != nil {
		return photo, nil, err
	}
	image, err := url.Parse(photo.Source.Large)
	if err != nil || image.Scheme != "https" || image.Host != "images.pexels.com" || image.User != nil || photo.ID != id {
		return photo, nil, ErrStock
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, image.String(), nil)
	if err != nil {
		return photo, nil, ErrStock
	}
	req.Header.Set("Accept", "image/jpeg,image/png,image/webp")
	res, err := s.client.Do(req)
	if err != nil {
		return photo, nil, ErrStock
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return photo, nil, ErrStock
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return photo, nil, ErrStock
	}
	if int64(len(data)) > limit {
		return photo, nil, ErrInvalid
	}
	return photo, data, nil
}
