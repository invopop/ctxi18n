package i18n_test

import (
	"testing"

	"github.com/invopop/ctxi18n/i18n"
	"github.com/stretchr/testify/assert"
)

func TestCode(t *testing.T) {
	c := i18n.Code("en-US")
	assert.Equal(t, "en-US", c.String())
	assert.Equal(t, i18n.Code("en"), c.Base())

	c = i18n.Code("en")
	assert.Equal(t, i18n.Code("en"), c.Base())

	c = i18n.Code("x")
	assert.Equal(t, i18n.Code("x"), c.Base())

	c = i18n.Code("")
	assert.Equal(t, i18n.Code(""), c.Base())
}

func TestCodeBase(t *testing.T) {
	c := i18n.Code("en-US")
	assert.Equal(t, "en", c.Base().String())

	c = i18n.Code("en")
	assert.Equal(t, "en", c.Base().String())

	c = i18n.Code("x")
	assert.Equal(t, "x", c.Base().String())

	c = i18n.Code("")
	assert.Equal(t, "", c.Base().String())
}

func TestParseAcceptLanguage(t *testing.T) {
	list := i18n.ParseAcceptLanguage("en")
	assert.Equal(t, []i18n.Code{"en"}, list)

	list = i18n.ParseAcceptLanguage("en-US, en;q=0.5")
	assert.Equal(t, []i18n.Code{"en-US", "en"}, list)

	list = i18n.ParseAcceptLanguage("en-US, en;q=0.5, es-419;q=0.8")
	assert.Equal(t, []i18n.Code{"en-US", "es-419", "en"}, list, "ordered by quality value")

	list = i18n.ParseAcceptLanguage("en-US;q=0.2,hr-HR;q=0.9")
	assert.Equal(t, []i18n.Code{"hr-HR", "en-US"}, list)

	list = i18n.ParseAcceptLanguage("fr;q=0.5, de, es;q=0.5, it")
	assert.Equal(t, []i18n.Code{"de", "it", "fr", "es"}, list, "equal quality values keep their order")

	list = i18n.ParseAcceptLanguage("en;q=0, es")
	assert.Equal(t, []i18n.Code{"es"}, list, "q=0 is not acceptable")

	list = i18n.ParseAcceptLanguage("en; Q = 0.3, es;q=bad")
	assert.Equal(t, []i18n.Code{"es", "en"}, list, "an invalid quality value counts as 1")

	list = i18n.ParseAcceptLanguage("fr;q=2, de;q=-1, it;q=NaN, pt;q=Inf, en;q=0.9, es")
	assert.Equal(t, []i18n.Code{"fr", "de", "it", "pt", "es", "en"}, list, "a quality value outside 0 to 1 counts as 1")

	assert.Empty(t, i18n.ParseAcceptLanguage(""))
	assert.Empty(t, i18n.ParseAcceptLanguage(" , "))
}
