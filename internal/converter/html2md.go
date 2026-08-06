package converter

import (
	"strings"

	md "github.com/JohannesKaufmann/html-to-markdown"
)

type Converter struct {
	conv *md.Converter
}

func NewConverter() *Converter {
	conv := md.NewConverter("", true, nil)

	return &Converter{
		conv: conv,
	}
}

func (c *Converter) Convert(html string) (string, error) {
	markdown, err := c.conv.ConvertString(html)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(markdown), nil
}
