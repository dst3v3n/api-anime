package videoextractor

import (
	"context"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/dst3v3n/api-anime/internal/domain/dto"
	"github.com/dst3v3n/api-anime/internal/ports"
)

var _ ports.VideoExtractor = (*YourUpload)(nil)

type YourUpload struct{}

func NewYourUpload() ports.VideoExtractor {
	return &YourUpload{}
}

func (y *YourUpload) ExtractVideoURL(ctx context.Context, embedURL string) ([]dto.VideoURL, error) {
	ctx, cancel := chromedp.NewContext(ctx) // Creación del contexto
	defer cancel()                          // Una vez finalice cancela el contexto

	// Acciones sin valor de retorno (Action[Void]) van juntas en Do.
	if err := chromedp.Do(ctx,
		chromedp.Navigate(embedURL),                 // URL donde va a navegar
		chromedp.WaitVisible(chromedp.CSS("video")), // Esperar hasta que sea visible el video
		chromedp.Sleep(20*time.Millisecond),         // Esperar 20 milisegundos
	); err != nil {
		return nil, err
	}

	// Evaluate devuelve un valor, así que se ejecuta con Run.
	videoSrc, err := chromedp.Run(ctx,
		chromedp.Evaluate[string](`document.querySelector('video').src`), // URL del video ofuscado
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
