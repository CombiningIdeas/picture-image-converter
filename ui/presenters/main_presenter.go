package presenters

import (
	"picture_image_converter/internal/config"
	"picture_image_converter/internal/core"
)

// MainPresenter handles main screen logic: conversion and language settings
type MainPresenter struct {
	converter core.ImageConverter
}

// NewMainPresenter creates a new presenter with required dependencies
func NewMainPresenter(converter core.ImageConverter) *MainPresenter {
	return &MainPresenter{
		converter: converter,
	}
}

// GetCurrentLanguage loads the current language from config, fallback to "en"
func (p *MainPresenter) GetCurrentLanguage() string {
	cfg, err := config.Load()
	if err != nil || cfg == nil {
		return "en"
	}

	return cfg.CurrentLanguage
}

// SaveLanguage persists the selected language
func (p *MainPresenter) SaveLanguage(lang string) error {
	return config.Save(&config.Config{CurrentLanguage: lang})
}

// ConvertImage performs the conversion and returns the result
func (p *MainPresenter) ConvertImage(srcPath string, opts core.ConvertOptions) (*core.ConvertResult, error) {
	return p.converter.Convert(srcPath, opts)
}
