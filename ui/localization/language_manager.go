package localization

import (
	"embed"
	"encoding/json"
	"sync"
)

//go:embed en.json ru.json fr.json es.json zh.json ar.json
var fs embed.FS

// Global holds the shared language manager instance
var Global *Manager

// Manager handles language switching and translation lookups
type Manager struct {
	mu           sync.RWMutex
	currentLang  string
	translations map[string]string
}

// New creates a new Manager with the specified language
func New(lang string) *Manager {
	m := &Manager{
		currentLang:  lang,
		translations: make(map[string]string),
	}

	m.loadLanguage(lang)

	return m
}

// SetLanguage switches the manager to the specified language
func (m *Manager) SetLanguage(lang string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := m.loadLanguage(lang); err != nil {
		return err
	}

	m.currentLang = lang

	return nil
}

// GetLanguage returns the currently active language code
func (m *Manager) GetLanguage() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.currentLang
}

// T returns the translation for the given key; if not found, returns the key itself
func (m *Manager) T(key string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if val, ok := m.translations[key]; ok {
		return val
	}

	return key
}

// loadLanguage reads the language file and loads translations into memory
func (m *Manager) loadLanguage(lang string) error {
	data, err := fs.ReadFile(lang + ".json")
	if err != nil {
		// fallback to English if requested language file is missing
		data, err = fs.ReadFile("en.json")
		if err != nil {
			return err
		}
	}

	var tmp map[string]string
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}

	m.translations = tmp

	return nil
}
