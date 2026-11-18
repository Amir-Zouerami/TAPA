package faker_test

import (
	"math/big"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting/faker"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

var persianLetters = regexp.MustCompile(`[\x{0600}-\x{06FF}]`)

func TestCatalogHasCoreModules(t *testing.T) {
	cat := faker.LoadCatalog()
	assert.ElementsMatch(t, []string{"en", "fa"}, cat.Locales)

	for _, m := range []string{"person", "location", "internet", "phone", "lorem", "number", "date", "string", "iran"} {
		assert.NotEmpty(t, cat.Modules[m], m)
	}

	assert.Contains(t, cat.Modules["person"], "fullName")
	assert.Contains(t, cat.Modules["iran"], "nationalId")
}

func TestGenerate_EnglishAndPersian(t *testing.T) {
	eng := faker.Shared()

	en, err := eng.Generate("person.fullName")
	require.NoError(t, err)
	assert.NotEmpty(t, en)
	assert.False(t, persianLetters.MatchString(en), en)

	fa, err := eng.Generate("fa.person.fullName")
	require.NoError(t, err)
	assert.True(t, persianLetters.MatchString(fa), "expected Persian text, got %q", fa)

	city, err := eng.Generate("fa.location.city")
	require.NoError(t, err)
	assert.True(t, persianLetters.MatchString(city), city)
}

func TestGenerate_Errors(t *testing.T) {
	eng := faker.Shared()

	for _, bad := range []string{"", "person", "nope.thing", "person.nope", "xx.person.fullName", "a.b.c.d"} {
		_, err := eng.Generate(bad)
		assert.Error(t, err, bad)
	}
}

func TestCall_RejectsHugeNumbersAndCallbacks(t *testing.T) {
	eng := faker.Shared()

	_, err := eng.Call("en", "string", "alpha", []any{int64(1_000_000_000)})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "limited")

	_, err = eng.Call("en", "string", "alpha", []any{map[string]any{"length": float64(1e9)}})
	require.Error(t, err)

	_, err = eng.Call("en", "helpers", "arrayElement", []any{func() {}})
	require.Error(t, err)

	out, err := eng.Call("en", "string", "alpha", []any{int64(12)})
	require.NoError(t, err)
	assert.Len(t, out, 12)
}

func TestSession_SeedIsReproducibleAndPrivate(t *testing.T) {
	eng := faker.Shared()
	draw := func() []string {
		sess := eng.NewSession()
		require.NoError(t, sess.Seed("en", 1234))

		var out []string
		for _, path := range []string{"person.fullName", "internet.email", "iran.nationalId", "number.int"} {
			v, err := sess.Generate(path)
			require.NoError(t, err)
			out = append(out, v)
		}

		return out
	}

	assert.Equal(t, draw(), draw(), "the same seed gives the same data, from any session")

	// Seeding a session never makes the shared (unseeded) generators repeat.
	sess := eng.NewSession()
	require.NoError(t, sess.Seed("en", 7))
	first, err := eng.Generate("string.uuid")
	require.NoError(t, err)
	require.NoError(t, sess.Seed("en", 7))
	second, err := eng.Generate("string.uuid")
	require.NoError(t, err)
	assert.NotEqual(t, first, second)
}

func TestSession_SeedLocalesAreIndependent(t *testing.T) {
	sess := faker.Shared().NewSession()
	require.NoError(t, sess.Seed("fa", 3))

	// English was not seeded in this session, so it still draws from the shared instance.
	a, err := sess.Generate("string.uuid")
	require.NoError(t, err)
	b, err := sess.Generate("string.uuid")
	require.NoError(t, err)
	assert.NotEqual(t, a, b)

	x, err := sess.Generate("fa.person.firstName")
	require.NoError(t, err)
	assert.True(t, persianLetters.MatchString(x))
}

func TestSession_ConcurrentSeededAndUnseededUse(t *testing.T) {
	eng := faker.Shared()

	var wg sync.WaitGroup

	results := make([]string, 8)

	for i := range results {
		wg.Add(1)

		go func() {
			defer wg.Done()

			sess := eng.NewSession()
			_ = sess.Seed("en", 99)
			v, _ := sess.Generate("string.uuid")
			results[i] = v
		}()
	}

	wg.Wait()

	for _, v := range results {
		assert.Equal(t, results[0], v, "every seeded session sees the same sequence, whatever else is running")
	}
}

func iranValues(t *testing.T, method string, n int) []string {
	t.Helper()

	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		v, err := faker.Shared().Generate("iran." + method)
		require.NoError(t, err)
		out = append(out, v)
	}

	return out
}

func TestIranNationalID(t *testing.T) {
	for _, id := range iranValues(t, "nationalId", 300) {
		require.Regexp(t, `^\d{10}$`, id)
		assert.NotEqual(t, strings.Repeat(id[:1], 10), id)

		sum := 0
		for i := 0; i < 9; i++ {
			sum += int(id[i]-'0') * (10 - i)
		}

		r := sum % 11
		want := r
		if r >= 2 {
			want = 11 - r
		}

		assert.Equal(t, want, int(id[9]-'0'), id)
	}

	// Known valid codes from the public algorithm description.
	for _, valid := range []string{"0499370899", "0684159414"} {
		sum := 0
		for i := 0; i < 9; i++ {
			sum += int(valid[i]-'0') * (10 - i)
		}
		r := sum % 11
		want := r
		if r >= 2 {
			want = 11 - r
		}
		assert.Equal(t, want, int(valid[9]-'0'), valid)
	}
}

func TestIranMobileLandlinePostal(t *testing.T) {
	for _, m := range iranValues(t, "mobile", 200) {
		assert.Regexp(t, `^09\d{9}$`, m)
	}

	intl, err := faker.Shared().Call("en", "iran", "mobile", []any{map[string]any{"international": true}})
	require.NoError(t, err)
	assert.Regexp(t, `^\+989\d{9}$`, intl)

	for _, l := range iranValues(t, "landline", 100) {
		assert.Regexp(t, `^0\d{10}$`, l)
	}

	rule := regexp.MustCompile(`^(?:[13-9]{4})[1346-9][013-9]{5}$`)
	for _, p := range iranValues(t, "postalCode", 200) {
		assert.Regexp(t, rule, p)
		assert.NotEqual(t, strings.Repeat(p[:1], 4), p[:4])
	}
}

func luhnValid(number string) bool {
	sum := 0
	double := false

	for i := len(number) - 1; i >= 0; i-- {
		d := int(number[i] - '0')
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}

		sum += d
		double = !double
	}

	return sum%10 == 0
}

func TestIranBankCardAndSheba(t *testing.T) {
	for _, c := range iranValues(t, "bankCard", 200) {
		require.Regexp(t, `^\d{16}$`, c)
		assert.True(t, luhnValid(c), c)
	}

	for _, s := range iranValues(t, "sheba", 200) {
		require.Regexp(t, `^IR\d{24}$`, s)

		// Move the country code and check digits to the end, letters to numbers (I=18, R=27).
		rearranged := s[4:] + "1827" + s[2:4]
		n, ok := new(big.Int).SetString(rearranged, 10)
		require.True(t, ok)
		assert.Equal(t, int64(1), new(big.Int).Mod(n, big.NewInt(97)).Int64(), s)
	}
}

func TestToPersianDigits(t *testing.T) {
	out, err := faker.Shared().Call("en", "iran", "toPersianDigits", []any{"09121234567"})
	require.NoError(t, err)
	assert.Equal(t, "۰۹۱۲۱۲۳۴۵۶۷", out)
}

func TestInstallResolvesFakerVariables(t *testing.T) {
	faker.Install()
	t.Cleanup(func() { domain.SetGeneratorProvider(nil) })

	got, unresolved := domain.ResolveTemplate("id={{$faker.iran.nationalId}} name={{$faker.fa.person.firstName}}", domain.VariableScope{})
	assert.Empty(t, unresolved)
	assert.Regexp(t, `id=\d{10} `, got)
	assert.True(t, persianLetters.MatchString(got), got)

	_, unresolved = domain.ResolveTemplate("{{$faker.nope.nothing}} {{$faker.person}}", domain.VariableScope{})
	assert.Equal(t, []string{"$faker.nope.nothing", "$faker.person"}, unresolved)
	assert.False(t, strings.Contains(got, "{{"))
}

func TestCatalog_MatchesBundleAndFrontendCopy(t *testing.T) {
	// Every catalogued generator must exist in the bundle (a stale catalog would offer names
	// that fail at send time). Generators that need arguments may still return other errors.
	for module, methods := range faker.LoadCatalog().Modules {
		for _, method := range methods {
			_, err := faker.Shared().Call("en", module, method, nil)
			if err != nil {
				assert.NotContains(t, err.Error(), "unknown faker", module+"."+method)
			}
		}
	}

	// The browser autocomplete reads a copy of the catalog; the build script writes both.
	goCopy, err := os.ReadFile("catalog.json")
	require.NoError(t, err)

	webCopy, err := os.ReadFile("../../../../frontend/src/shared/lib/fakerCatalog.json")
	require.NoError(t, err)
	assert.Equal(t, string(goCopy), string(webCopy), "run `npm run build:faker` in frontend/")
}

func TestToPersianDigitsWithoutArgumentIsEmpty(t *testing.T) {
	out, err := faker.Shared().Generate("iran.toPersianDigits")
	require.NoError(t, err)
	assert.Equal(t, "", out)
}

func TestCall_BoundsOfValueGeneratorsMayBeLarge(t *testing.T) {
	eng := faker.Shared()

	out, err := eng.Call("en", "number", "int", []any{map[string]any{"min": float64(100000), "max": float64(999999)}})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, out, int64(100000))

	_, err = eng.Call("en", "number", "int", []any{map[string]any{"min": float64(0), "max": float64(1e12)}})
	require.NoError(t, err)

	// Sizes stay capped even there, and everywhere else.
	_, err = eng.Call("en", "number", "float", []any{map[string]any{"fractionDigits": float64(1e6)}})
	require.Error(t, err)

	_, err = eng.Call("en", "lorem", "paragraphs", []any{float64(500000)})
	require.Error(t, err)

	_, err = eng.Call("en", "string", "numeric", []any{map[string]any{"length": float64(500000)}})
	require.Error(t, err)
}
