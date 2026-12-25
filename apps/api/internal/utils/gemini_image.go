package utils

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"google.golang.org/genai"
)

const defaultGeminiImageModel = "gemini-nano-banana-3"

func DownloadImage(ctx context.Context, imageURL string) ([]byte, string, error) {
	if strings.TrimSpace(imageURL) == "" || (!strings.HasPrefix(imageURL, "https://") && !strings.HasPrefix(imageURL, "http://")) {
		return nil, "", errors.New("a valid image URL is required")
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create image request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("failed to download image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("image download failed with status: %d", resp.StatusCode)
	}

	// Prevent downloading excessively large images (10 MB).
	const maxImageSize = 10 << 20

	imageBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxImageSize+1))
	if err != nil {
		return nil, "", fmt.Errorf("failed to read image: %w", err)
	}

	if len(imageBytes) == 0 {
		return nil, "", errors.New("downloaded image is empty")
	}

	if len(imageBytes) > maxImageSize {
		return nil, "", errors.New("image exceeds maximum allowed size")
	}

	imageMIME := http.DetectContentType(imageBytes)

	return imageBytes, imageMIME, nil
}

// GenerateImageWithGemini sends a text prompt to a Gemini image-generation model (e.g. Nano Banana)
// and returns the raw generated image bytes along with its MIME type.
func GenerateOrEditImageWithGemini(
	ctx context.Context,
	apiKey, modelName, prompt string,
	imageBytes []byte,
	imageMIME string,
) ([]byte, string, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, "", errors.New("gemini api key is not configured")
	}
	if strings.TrimSpace(prompt) == "" {
		return nil, "", errors.New("prompt is required")
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, "", fmt.Errorf("failed to create gemini client: %w", err)
	}

	if strings.TrimSpace(modelName) == "" {
		modelName = defaultGeminiImageModel
	}

	parts := []*genai.Part{
		genai.NewPartFromText(prompt),
	}

	// Attach the source image when editing
	if len(imageBytes) > 0 {
		if strings.TrimSpace(imageMIME) == "" {
			imageMIME = http.DetectContentType(imageBytes)
		}
		parts = append(parts, genai.NewPartFromBytes(imageBytes, imageMIME))
	}

	contents := []*genai.Content{
		genai.NewContentFromParts(parts, genai.RoleUser),
	}

	genCfg := &genai.GenerateContentConfig{
		ResponseModalities: []string{"TEXT", "IMAGE"},
	}

	resp, err := client.Models.GenerateContent(ctx, modelName, contents, genCfg)
	if err != nil {
		return nil, "", fmt.Errorf("gemini image generation failed: %w", err)
	}

	for _, candidate := range resp.Candidates {
		if candidate == nil || candidate.Content == nil {
			continue
		}
		for _, part := range candidate.Content.Parts {
			if part != nil && part.InlineData != nil && len(part.InlineData.Data) > 0 {
				mimeType := strings.TrimSpace(part.InlineData.MIMEType)
				if mimeType == "" {
					mimeType = "image/png"
				}
				return part.InlineData.Data, mimeType, nil
			}
		}
	}

	return nil, "", errors.New("gemini returned no image data")
}
