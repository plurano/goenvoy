package whisparr_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	"github.com/golusoris/goenvoy/arr/whisparr"
)

func Example() {
	// Create a new Whisparr v2 client (Sonarr-based).
	client, err := whisparr.New("http://localhost:6969", "your-api-key")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// Get system status.
	status, err := client.GetSystemStatus(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s version %s\n", status.AppName, status.Version)

	// Get all series.
	series, err := client.GetAllSeries(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Total series: %d\n", len(series))
}

func Example_v3() {
	// Create a new Whisparr v3 client (Radarr-based).
	client, err := whisparr.NewV3("http://localhost:6969", "your-api-key")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// Get all movies.
	movies, err := client.GetAllMovies(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Total movies: %d\n", len(movies))
}

func ExampleClient_GetQueueWithOptions() {
	client, err := whisparr.New("http://localhost:6969", "your-api-key")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	queue, err := client.GetQueueWithOptions(ctx, whisparr.QueueOptions{
		Page:           1,
		PageSize:       20,
		IncludeUnknown: false,
		IncludeParent:  true,
		IncludeItem:    true,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Queue records: %d\n", len(queue.Records))
}

func ExampleClient_DeleteQueueItemWithOptions() {
	client, err := whisparr.New("http://localhost:6969", "your-api-key")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	err = client.DeleteQueueItemWithOptions(ctx, 42, whisparr.QueueDeleteOptions{
		RemoveFromClient: true,
		Blocklist:        false,
		SkipRedownload:   true,
	})
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleClientV3_GetQueueWithOptions() {
	client, err := whisparr.NewV3("http://localhost:6969", "your-api-key")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	queue, err := client.GetQueueWithOptions(ctx, whisparr.QueueOptions{
		Page:           1,
		PageSize:       20,
		IncludeUnknown: false,
		IncludeParent:  false, // ignored by Whisparr v3
		IncludeItem:    true,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Queue records: %d\n", len(queue.Records))
}

func ExampleClientV3_DeleteQueueItemWithOptions() {
	client, err := whisparr.NewV3("http://localhost:6969", "your-api-key")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	err = client.DeleteQueueItemWithOptions(ctx, 42, whisparr.QueueDeleteOptions{
		RemoveFromClient: true,
		Blocklist:        false,
		SkipRedownload:   true,
		ChangeCategory:   false,
	})
	if err != nil {
		log.Fatal(err)
	}
}

func ExampleClientV3_GetManualImportCandidates() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `[{"id":1,"name":"scene.mkv","relativePath":"scene.mkv","path":"/downloads/scene.mkv","size":1048576,"quality":{"quality":{"id":1,"name":"SDTV","source":"television","resolution":480},"revision":{"version":1,"real":0,"isRepack":false}},"languages":[],"customFormats":[],"rejections":[]}]`)
	}))
	defer server.Close()

	client, err := whisparr.NewV3(server.URL, "test-key")
	if err != nil {
		return
	}

	candidates, err := client.GetManualImportCandidates(context.Background(), whisparr.ManualImportOptionsV3{
		DownloadID:          "ABC123",
		FilterExistingFiles: true,
	})
	if err != nil {
		return
	}

	for _, c := range candidates {
		fmt.Println(c.Name)
	}
	// Output:
	// scene.mkv
}

// ExampleClient_GetEpisodeDetails shows reading an episode with nested series and file.
func ExampleClient_GetEpisodeDetails() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		const body = `{"id":42,"title":"Episode One","series":{"id":7,"title":"Series One"},
			"episodeFile":{"id":9,"path":"/media/a.mkv"}}`
		w.Header().Set("Content-Type", "application/json")
		if _, err := fmt.Fprint(w, body); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	client, err := whisparr.New(server.URL, "test-key")
	if err != nil {
		return
	}
	details, err := client.GetEpisodeDetails(context.Background(), 42)
	if err != nil {
		return
	}
	fmt.Println(details.Title)
	if details.Series != nil {
		fmt.Println(details.Series.Title)
	}
	if details.EpisodeFile != nil {
		fmt.Println(details.EpisodeFile.Path)
	}
	// Output:
	// Episode One
	// Series One
	// /media/a.mkv
}

// ExampleClient_GetEpisodesWithOptions shows listing a series' episodes with their files.
func ExampleClient_GetEpisodesWithOptions() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(r.URL.RawQuery)
		const body = `[{"id":42,"title":"Episode One","episodeFile":{"id":9,"path":"/media/a.mkv"}}]`
		w.Header().Set("Content-Type", "application/json")
		if _, err := fmt.Fprint(w, body); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	client, err := whisparr.New(server.URL, "test-key")
	if err != nil {
		return
	}
	eps, err := client.GetEpisodesWithOptions(context.Background(), whisparr.EpisodeListOptions{
		SeriesID:           7,
		IncludeEpisodeFile: true,
	})
	if err != nil {
		return
	}
	for _, ep := range eps {
		fmt.Println(ep.Title)
		if ep.EpisodeFile != nil {
			fmt.Println(ep.EpisodeFile.Path)
		}
	}
	// Output:
	// includeEpisodeFile=true&seriesId=7
	// Episode One
	// /media/a.mkv
}
