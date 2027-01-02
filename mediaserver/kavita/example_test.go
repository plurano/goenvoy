package kavita_test

import (
	"context"
	"fmt"
	"log"

	"github.com/plurano/goenvoy/mediaserver/kavita/v2"
)

func Example() {
	c, err := kavita.New("http://localhost:5000", "your-api-key")
	if err != nil {
		log.Fatal(err)
	}
	libs, err := c.GetLibraries(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(libs))
}

// ExampleClient_GetSeries prints the number of series in one library.
func ExampleClient_GetSeries() {
	c, err := kavita.New("http://localhost:5000", "your-api-key")
	if err != nil {
		log.Fatal(err)
	}
	series, err := c.GetSeries(context.Background(), 1)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(series))
}
