package misc

import (
	"sync"
	"testing"
)

func TestNormalizeLocaleConcurrent(t *testing.T) {
	localesMu.Lock()
	delete(localesCache, "pt-br")
	delete(localesCache, "ru")
	delete(localesCache, "und")
	localesMu.Unlock()

	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for _, tc := range []struct{ src, locale, lang string }{
				{"pt-br", "pt-BR", "pt"}, {"ru", "ru", "ru"}, {"und", "en_US", "en"},
			} {
				locale, lang := NormalizeLocale(tc.src)
				if locale != tc.locale || lang != tc.lang {
					t.Errorf("NormalizeLocale(%q) = (%q, %q), want (%q, %q)", tc.src, locale, lang, tc.locale, tc.lang)
				}
			}
		}()
	}
	close(start)
	wg.Wait()
}
