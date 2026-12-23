package videoextractor

import (
	"context"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/ports"
)

var _ ports.VideoExtractor = (*StreamStape)(nil)

type StreamStape struct{}

func NewStreamStape() ports.VideoExtractor {
	return &StreamStape{}
}

func (t *StreamStape) ExtractVideoURL(ctx context.Context, embedURL string) ([]dto.VideoURL, error) {
	ctx, cancel := chromedp.NewContext(ctx)
	defer cancel()

	var videoSrc string

	if err := chromedp.Do(ctx,
		chromedp.Navigate(embedURL),
		chromedp.WaitVisible(chromedp.CSS("video")),
		chromedp.Sleep(20*time.Millisecond),
	); err != nil {
		return nil, err
	}

	videoSrc, err := chromedp.Run(ctx,
		chromedp.Evaluate[string](`document.querySelector('video').src`),
	)
	if err != nil {
		return nil, err
	}

	return []dto.VideoURL{
		{
			URL:        videoSrc,
			Resolution: "default",
		},
	}, nil
}
