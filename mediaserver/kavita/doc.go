// Package kavita provides a client for the Kavita REST API.
//
// Kavita is a self-hosted digital library for comics, manga, and ebooks.
// Every request carries the API key in the X-Api-Key header, which needs Kavita 0.8.9 or later.
//
// Usage:
//
//	c, err := kavita.New("http://localhost:5000", "your-api-key")
//	libraries, err := c.GetLibraries(context.Background())
package kavita
