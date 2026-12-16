package bot

import (
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path"
	"strconv"

	"github.com/flopp/airports-mastodon-bot/internal/airports"
	sm "github.com/flopp/go-staticmaps"
	"github.com/golang/geo/s2"
)

// aerialPlaceholderSize is the size in bytes of the "Map data not yet
// available" placeholder tile that the ArcGIS World Imagery provider serves
// for areas without aerial imagery. Note that a size *threshold* does not
// work here, because real imagery tiles can be smaller than the placeholder
// (near-uniform ocean or desert tiles); only the placeholder's exact size
// identifies it reliably.
const aerialPlaceholderSize = 2521

// aerialTileSize is the tile size in pixels used by the ArcGIS World Imagery provider.
const aerialTileSize = 256

// aerialImageSize is the size in pixels of the rendered airport images.
const aerialImageSize = 1024

// tileUserAgent matches the user agent that go-staticmaps sends when downloading tiles.
const tileUserAgent = "Mozilla/5.0+(compatible; go-staticmaps/0.1; https://github.com/flopp/go-staticmaps)"

// mercatorYFraction returns the vertical Web Mercator tile coordinate
// fraction (in [0,1]) of the given latitude in degrees.
func mercatorYFraction(lat float64) float64 {
	latRad := lat * math.Pi / 180.0
	return (1.0 - math.Log(math.Tan(latRad)+1.0/math.Cos(latRad))/math.Pi) / 2.0
}

// renderZoom reproduces the zoom level that go-staticmaps will use when
// rendering the given bounding box into a 1024x1024 image (see
// Context.determineZoom).
func renderZoom(bbox *s2.Rect) int {
	tilesW := float64(aerialImageSize / aerialTileSize)
	tilesH := float64(aerialImageSize / aerialTileSize)

	minX := (bbox.Lo().Lng.Degrees() + 180.0) / 360.0
	maxX := (bbox.Hi().Lng.Degrees() + 180.0) / 360.0
	minY := mercatorYFraction(bbox.Lo().Lat.Degrees())
	maxY := mercatorYFraction(bbox.Hi().Lat.Degrees())

	dx := maxX - minX
	for dx < 0 {
		dx++
	}
	for dx > 1 {
		dx--
	}
	dy := math.Abs(maxY - minY)

	for zoom := 1; zoom < 30; zoom++ {
		tiles := float64(uint(1) << uint(zoom))
		if dx*tiles > tilesW || dy*tiles > tilesH {
			return zoom - 1
		}
	}

	return 30
}

// tileURL builds the download URL of a tile, mirroring TileFetcher.url.
func tileURL(tiles *sm.TileProvider, zoom, x, y int) string {
	shard := ""
	if ss := len(tiles.Shards); ss > 0 {
		shard = tiles.Shards[(x+y)%ss]
	}
	return fmt.Sprintf(tiles.URLPattern, shard, zoom, x, y, tiles.APIKey)
}

// tileCachePath returns the path of the tile in the user cache directory,
// using the same layout as go-staticmaps' tile cache.
func tileCachePath(tiles *sm.TileProvider, zoom, x, y int) (string, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return path.Join(cacheDir, tiles.Name, strconv.Itoa(zoom), strconv.Itoa(x), strconv.Itoa(y)), nil
}

// fetchTile returns the raw bytes of a tile, from the user cache if present,
// or downloaded from the tile provider (and added to the cache) otherwise.
func fetchTile(tiles *sm.TileProvider, zoom, x, y int) ([]byte, error) {
	fileName, err := tileCachePath(tiles, zoom, x, y)
	if err == nil {
		if data, err := os.ReadFile(fileName); err == nil {
			return data, nil
		}
	} else {
		fileName = ""
	}

	req, err := http.NewRequest("GET", tileURL(tiles, zoom, x, y), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", tileUserAgent)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// Great! Nothing to do.
	case http.StatusNotFound:
		return nil, fmt.Errorf("tile not found: %s", req.URL)
	default:
		return nil, fmt.Errorf("GET %s: %s", req.URL, resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if fileName != "" {
		// best effort: store the tile in the cache so that the renderer
		// (which uses the same cache layout) does not download it again
		if err := os.MkdirAll(path.Dir(fileName), 0o777); err == nil {
			_ = os.WriteFile(fileName, data, 0o666)
		}
	}

	return data, nil
}

// HasAerialImagery checks whether the given tile provider serves real imagery
// (i.e. not only "Map data not yet available" placeholder tiles) for the
// bounding box that DrawAirport would render for the airport.
func HasAerialImagery(airport *airports.Airport, tiles *sm.TileProvider) (bool, error) {
	bbox, err := createBbox(airport, 0.002)
	if err != nil {
		return false, err
	}

	zoom := renderZoom(bbox)
	n := float64(uint(1) << uint(zoom))

	x0 := int((bbox.Lo().Lng.Degrees() + 180.0) / 360.0 * n)
	x1 := int((bbox.Hi().Lng.Degrees() + 180.0) / 360.0 * n)
	y0 := int(mercatorYFraction(bbox.Hi().Lat.Degrees()) * n)
	y1 := int(mercatorYFraction(bbox.Lo().Lat.Degrees()) * n)
	for x1 < x0 {
		// bounding box wraps over the antimeridian
		x1 += int(n)
	}

	for x := x0; x <= x1; x++ {
		for y := y0; y <= y1; y++ {
			data, err := fetchTile(tiles, zoom, x, y)
			if err != nil {
				return false, err
			}
			if len(data) != aerialPlaceholderSize {
				return true, nil
			}
		}
	}

	return false, nil
}
