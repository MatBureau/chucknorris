package chucknorris

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// Joke représente une blague renvoyée par l'API.
type Joke struct {
	Categories []string `json:"categories"`
	CreatedAt  string   `json:"created_at"`
	IconURL    string   `json:"icon_url"`
	ID         string   `json:"id"`
	UpdatedAt  string   `json:"updated_at"`
	URL        string   `json:"url"`
	Value      string   `json:"value"`
}

// String renvoie la blague prête à afficher.
func (j Joke) ToString() string {
	if len(j.Categories) > 0 {
		return fmt.Sprintf("[%s] %s", j.Categories[0], j.Value)
	}
	return j.Value
}

// Pretty affiche la blague avec quelques métadonnées.
func (j Joke) Pretty() string {
	cat := "no-category"
	if len(j.Categories) > 0 {
		cat = j.Categories[0]
	}
	return fmt.Sprintf("ID: %s\nCat: %s\nUpdated: %s\nURL: %s\n\n%s",
		j.ID, cat, j.UpdatedAt, j.URL, j.Value)
}

// SearchResponse représente la réponse de /jokes/search.
type SearchResponse struct {
	Total  int    `json:"total"`
	Result []Joke `json:"result"`
}

// Client HTTP pour l'API Chuck Norris.
type Client struct {
	baseURL string
	http    *http.Client
}

// New crée un client avec timeout par défaut.
func New() *Client {
	return &Client{
		baseURL: "https://api.chucknorris.io",
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// NewWithHTTP permet d’injecter un http.Client personnalisé (proxy, retry, etc.).
func NewWithHTTP(h *http.Client) *Client {
	if h == nil {
		h = &http.Client{Timeout: 10 * time.Second}
	}
	return &Client{
		baseURL: "https://api.chucknorris.io",
		http:    h,
	}
}

// Random récupère une blague aléatoire.
func (c *Client) Random(ctx context.Context) (*Joke, error) {
	var j Joke
	if err := c.get(ctx, "/jokes/random", nil, &j); err != nil {
		return nil, err
	}
	return &j, nil
}

// RandomInCategory récupère une blague aléatoire dans une catégorie.
func (c *Client) RandomInCategory(ctx context.Context, category string) (*Joke, error) {
	if category == "" {
		return nil, errors.New("category is required")
	}
	params := url.Values{}
	params.Set("category", category)
	var j Joke
	if err := c.get(ctx, "/jokes/random", params, &j); err != nil {
		return nil, err
	}
	return &j, nil
}

// Categories liste toutes les catégories.
func (c *Client) Categories(ctx context.Context) ([]string, error) {
	var cats []string
	if err := c.get(ctx, "/jokes/categories", nil, &cats); err != nil {
		return nil, err
	}
	return cats, nil
}

// Search recherche des blagues par mot-clé.
func (c *Client) Search(ctx context.Context, query string) (*SearchResponse, error) {
	if query == "" {
		return nil, errors.New("query is required")
	}
	params := url.Values{}
	params.Set("query", query)

	var res SearchResponse
	if err := c.get(ctx, "/jokes/search", params, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// JokeByID récupère une blague par son ID.
func (c *Client) JokeByID(ctx context.Context, id string) (*Joke, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	var j Joke
	if err := c.get(ctx, "/jokes/"+url.PathEscape(id), nil, &j); err != nil {
		return nil, err
	}
	return &j, nil
}

// --- interne ---

func (c *Client) get(ctx context.Context, path string, params url.Values, out any) error {
	u, _ := url.Parse(c.baseURL)
	u.Path = path
	if params != nil {
		u.RawQuery = params.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// L’API renvoie simplement du texte en cas d’erreur ; on se contente du status.
		return fmt.Errorf("api error: %s", resp.Status)
	}

	return json.NewDecoder(resp.Body).Decode(out)
}
