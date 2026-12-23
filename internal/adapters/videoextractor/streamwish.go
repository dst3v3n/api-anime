package videoextractor

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/ports"
)

type StreamWish struct{}

var _ ports.VideoExtractor = (*StreamWish)(nil)

func NewStreamWish() ports.VideoExtractor {
	return &StreamWish{}
}

type resultado struct {
	urls []dto.VideoURL
	err  error
}

func (t *StreamWish) ExtractVideoURL(ctx context.Context, embedURL string) ([]dto.VideoURL, error) {
	archivos := []string{"master.m3u8", "master.txt"}

	ctx, cancel := chromedp.NewContext(ctx)
	defer cancel()
	ctx, timeoutCancel := context.WithTimeout(ctx, 15*time.Second)
	defer timeoutCancel()

	// Suscribirse ANTES de navegar para no perder eventos.
	responses := chromedp.Events(ctx, network.ResponseReceived)

	resCh := make(chan resultado, 1) // una sola escritura, nunca bloquea

	go func() {
		for ev, err := range responses {
			if err != nil {
				resCh <- resultado{err: err}
				return
			}
			if ev.Type != network.ResourceTypeXHR ||
				!slices.Contains(archivos, path.Base(ev.Response.URL)) {
				continue
			}

			res, err := chromedp.Call(ctx, network.GetResponseBody,
				network.GetResponseBodyParams{RequestID: ev.RequestID})
			if err != nil {
				resCh <- resultado{err: fmt.Errorf("error al leer el búfer de red de Chrome: %w", err)}
				return
			}
			resCh <- resultado{urls: parseMaster(res.Body, ev.Response.URL)}
			return
		}
	}()

	if err := chromedp.Do(ctx, chromedp.Navigate(embedURL)); err != nil {
		return nil, fmt.Errorf("error al automatizar la navegación: %w", err)
	}

	select {
	case r := <-resCh:
		return r.urls, r.err
	case <-ctx.Done():
		return nil, fmt.Errorf("no se encontró el master playlist: %w", ctx.Err())
	}
}

func parseMaster(body []byte, masterURL string) []dto.VideoURL {
	var urls []dto.VideoURL
	var ultimaEtiquetaStream string

	baseURL := ""
	if i := strings.LastIndex(masterURL, "/"); i != -1 {
		baseURL = masterURL[:i+1]
	}

	scanner := bufio.NewScanner(bytes.NewReader(body))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if strings.HasPrefix(line, "#EXT-X-STREAM-INF:") {
			ultimaEtiquetaStream = line
			continue
		}

		if ultimaEtiquetaStream != "" && line != "" && !strings.HasPrefix(line, "#") {
			if idx := strings.Index(ultimaEtiquetaStream, "RESOLUTION="); idx != -1 {
				sub := ultimaEtiquetaStream[idx+len("RESOLUTION="):]
				if c := strings.Index(sub, ","); c != -1 {
					sub = sub[:c]
				}
				if partes := strings.Split(sub, "x"); len(partes) == 2 {
					urls = append(urls, dto.VideoURL{
						URL:        baseURL + line,
						Resolution: partes[1] + "p",
					})
				}
			}
		}
		ultimaEtiquetaStream = ""
	}
	return urls
}
