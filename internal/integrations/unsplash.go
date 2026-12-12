package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/pocketpress/pocketpress/internal/store"
)

var (
	ErrUnsplash = errors.New("Unsplash request failed. Check your access key and quota, then try again")
	unsplashID  = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")
)

const unsplashAPI = "https://api.unsplash.com"

type unsplashPhoto struct {
	ID     string                          `json:"id"`
	Alt    string                          `json:"alt_description"`
	Width  int                             `json:"width"`
	Height int                             `json:"height"`
	URLs   struct{ Small, Regular string } `json:"urls"`
	User   struct{ Name, Username string } `json:"user"`
	Links  struct {
		DownloadLocation string `json:"download_location"`
	} `json:"links"`
}

type UnsplashResult struct {
	ID           string            `json:"id"`
	Alt          string            `json:"alt"`
	URL          string            `json:"url"`
	Photographer string            `json:"photographer"`
	Source       map[string]string `json:"src"`
}

type UnsplashResults struct {
	Photos []UnsplashResult `json:"photos"`
	Total  int              `json:"total_results"`
}

func (s *Service) unsplash(ctx context.Context, key, endpoint string, out any) (int, error) {
	if key == "" {
		return 0, ErrStockDisabled
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil || req.URL.Scheme != "https" || req.URL.Host != "api.unsplash.com" || req.URL.User != nil {
		return 0, ErrUnsplash
	}
	req.Header.Set("Authorization", "Client-ID "+key)
	req.Header.Set("Accept-Version", "v1")
	res, err := s.client.Do(req)
	if err != nil {
		return 0, ErrUnsplash
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 0, ErrUnsplash
	}
	if out != nil && json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(out) != nil {
		return 0, ErrUnsplash
	}
	total, _ := strconv.Atoi(res.Header.Get("X-Total"))
	return total, nil
}

func (s *Service) ConnectUnsplash(ctx context.Context, key string) error {
	key = strings.TrimSpace(key)
	if key == "" || len(key) > 1024 || strings.ContainsAny(key, "\r\n\x00") {
		return ErrInvalid
	}
	var photos []unsplashPhoto
	if _, err := s.unsplash(ctx, key, unsplashAPI+"/photos?per_page=1", &photos); err != nil {
		return err
	}
	return s.save(ctx, "unsplash", key)
}

func (p unsplashPhoto) profile() string {
	return "https://unsplash.com/@" + url.PathEscape(p.User.Username) + "?utm_source=pocketpress&utm_medium=referral"
}

func validImage(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host == "images.unsplash.com" && u.User == nil && u.Path != ""
}

func (s *Service) SearchUnsplash(ctx context.Context, query string, page int) (UnsplashResults, error) {
	var key string
	result := UnsplashResults{Photos: []UnsplashResult{}}
	if len(query) > 200 || page < 1 || page > 1000 {
		return result, ErrInvalid
	}
	if err := s.read(ctx, "unsplash", &key); err != nil {
		return result, err
	}
	params := url.Values{"per_page": {"12"}, "page": {strconv.Itoa(page)}}
	var photos []unsplashPhoto
	if query == "" {
		total, err := s.unsplash(ctx, key, unsplashAPI+"/photos?"+params.Encode(), &photos)
		if err != nil {
			return result, err
		}
		result.Total = total
	} else {
		params.Set("query", query)
		var search struct {
			Results []unsplashPhoto
			Total   int
		}
		if _, err := s.unsplash(ctx, key, unsplashAPI+"/search/photos?"+params.Encode(), &search); err != nil {
			return result, err
		}
		result.Total, photos = search.Total, search.Results
	}
	for _, p := range photos {
		if !unsplashID.MatchString(p.ID) || !validImage(p.URLs.Small) || p.User.Username == "" {
			continue
		}
		result.Photos = append(result.Photos, UnsplashResult{ID: p.ID, Alt: p.Alt, URL: p.profile(), Photographer: p.User.Name, Source: map[string]string{"medium": p.URLs.Small}})
	}
	return result, nil
}

// Resolve the ID server-side and notify Unsplash of the selection. Only the
// hotlink and attribution are saved. Image bytes stay on the provider CDN.
func (s *Service) LinkUnsplash(ctx context.Context, id, folderID, uploaderID string) (store.Media, error) {
	var key string
	var p unsplashPhoto
	if !unsplashID.MatchString(id) {
		return store.Media{}, ErrInvalid
	}
	if err := s.read(ctx, "unsplash", &key); err != nil {
		return store.Media{}, err
	}
	endpoint := unsplashAPI + "/photos/" + id
	if _, err := s.unsplash(ctx, key, endpoint, &p); err != nil {
		return store.Media{}, err
	}
	if p.ID != id || !validImage(p.URLs.Regular) || p.User.Name == "" || p.User.Username == "" || p.Width <= 0 || p.Height <= 0 {
		return store.Media{}, ErrUnsplash
	}
	location, err := url.Parse(p.Links.DownloadLocation)
	if err != nil || location.Path != "/photos/"+id+"/download" {
		return store.Media{}, ErrUnsplash
	}
	if _, err = s.unsplash(ctx, key, p.Links.DownloadLocation, nil); err != nil {
		return store.Media{}, err
	}
	mediaID, err := store.NewID()
	if err != nil {
		return store.Media{}, err
	}
	return store.CreateMedia(ctx, s.db, store.NewMedia{
		ID: mediaID, FolderID: folderID, FileKey: "unsplash/" + mediaID, OriginalName: "unsplash-" + id + ".jpg",
		Storage: "unsplash", UploadedBy: uploaderID, Alt: p.Alt, Mime: "image/jpeg", Width: &p.Width, Height: &p.Height,
		Unsplash: &store.UnsplashPhoto{URL: p.URLs.Regular, Photographer: p.User.Name, Profile: p.profile()},
	})
}
