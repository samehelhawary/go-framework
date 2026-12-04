package str_test

import (
	"slices"
	"testing"

	"go.laravel.com/str"
)

func TestStrings(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"Title", str.Title("a nice title"), "A Nice Title"},
		{"Title keeps apostrophes inside words", str.Title("don't stop me now"), "Don't Stop Me Now"},
		{"UpperFirst", str.UpperFirst("élan vital"), "Élan vital"},
		{"Headline from studly case", str.Headline("EmailNotificationSent"), "Email Notification Sent"},
		{"Headline from snake case", str.Headline("first_name"), "First Name"},
		{"Snake keeps capitals in a row together", str.Snake("UserID"), "user_id"},
		{"Snake splits an acronym from the next word", str.Snake("HTTPServer"), "http_server"},
		{"Snake from words", str.Snake("create posts-table"), "create_posts_table"},
		{"Kebab", str.Kebab("BlogPost"), "blog-post"},
		{"Studly", str.Studly("blog_post"), "BlogPost"},
		{"Camel", str.Camel("create_posts_table"), "createPostsTable"},
		{"Slug", str.Slug("  Hello   World!  "), "hello-world"},
		{"Slug keeps accents", str.Slug("Café au lait"), "café-au-lait"},
		{"Limit cuts at characters", str.Limit("The quick brown fox", 9), "The quick..."},
		{"Limit counts characters, not bytes", str.Limit("这是一段中文", 2), "这是..."},
		{"Limit leaves short text", str.Limit("Short.", 9), "Short."},
		{"Words", str.Words("Perfectly balanced, as all things should be.", 3), "Perfectly balanced, as..."},
		{"Squish", str.Squish("  laravel    framework  "), "laravel framework"},
		{"Words keeps white space between kept words", str.Words("  Taylor   Otwell  Laravel", 2), "  Taylor   Otwell..."},
		{"Words of none", str.Words("Taylor", 0), "..."},
		{"LowerFirst", str.LowerFirst("Élan"), "élan"},
		{"SlugWith", str.SlugWith("Hello World!", "_"), "hello_world"},
		{"ASCII", str.ASCII("Ünïcödé Straße"), "Unicode Strasse"},
		{"ASCII transliterates Cyrillic", str.ASCII("Привет, мир"), "Privet, mir"},
		{"ASCII drops what it doesn't know", str.ASCII("日本 café"), " cafe"},

		{"After", str.After("app/Http/Kernel", "/"), "Http/Kernel"},
		{"After without a match", str.After("hannah", "xxxx"), "hannah"},
		{"After an empty search", str.After("hannah", ""), "hannah"},
		{"AfterLast", str.AfterLast("app/Http/Kernel", "/"), "Kernel"},
		{"Before", str.Before("ééé hannah", "n"), "ééé ha"},
		{"Before without a match", str.Before("hannah", "xxxx"), "hannah"},
		{"BeforeLast", str.BeforeLast("ééé hannah", "n"), "ééé han"},
		{"Between", str.Between("[a] and [b]", "[", "]"), "a] and [b"},
		{"Between without a start", str.Between("abc", "x", "c"), "ab"},
		{"Between with an empty end", str.Between("abc", "a", ""), "abc"},
		{"BetweenFirst", str.BetweenFirst("[a] and [b]", "[", "]"), "a"},
		{"Take counts characters", str.Take("这是一段中文", 2), "这是"},
		{"Take more than there is", str.Take("abc", 10), "abc"},

		{"Start adds a prefix", str.Start("this/string", "/"), "/this/string"},
		{"Start keeps one prefix", str.Start("//this/string", "/"), "/this/string"},
		{"Finish keeps one cap", str.Finish("this/string//", "/"), "this/string/"},
		{"ReplaceLast", str.ReplaceLast("the fox the dog", "the", "a"), "the fox a dog"},
		{"ReplaceLast of nothing", str.ReplaceLast("abc", "", "x"), "abc"},
		{"ReplaceStart", str.ReplaceStart("Hello World Hello", "Hello", "Hi"), "Hi World Hello"},
		{"ReplaceStart elsewhere", str.ReplaceStart("World Hello", "Hello", "Hi"), "World Hello"},
		{"ReplaceEnd", str.ReplaceEnd("Hello World World", "World", "Laravel"), "Hello World Laravel"},
		{"Swap", str.Swap("Tacos are great!", map[string]string{"Tacos": "Burritos", "great": "fantastic"}), "Burritos are fantastic!"},
		{"Swap never replaces a replacement", str.Swap("ab", map[string]string{"a": "b", "b": "a"}), "ba"},
		{"Swap tries longer keys first", str.Swap("abc", map[string]string{"a": "x", "ab": "y"}), "yc"},
		{"Swap skips an empty key", str.Swap("abc", map[string]string{"": "x"}), "abc"},

		{"LimitWith", str.LimitWith("The quick brown fox", 9, " →"), "The quick →"},
		{"WordsWith", str.WordsWith("Taylor\nOtwell", 1, " (more)"), "Taylor (more)"},
		{"WordWrap", str.WordWrap("The quick brown fox", 10), "The quick\nbrown fox"},
		{"WordWrap keeps a long word whole", str.WordWrap("A very long woooooooooooord.", 8), "A very\nlong\nwoooooooooooord."},
		{"WordWrap keeps line breaks", str.WordWrap("Hello\nthe world", 5), "Hello\nthe\nworld"},

		{"PadStart", str.PadStart("42", 5, '0'), "00042"},
		{"PadEnd", str.PadEnd("Alien", 10, '-'), "Alien-----"},
		{"PadBoth puts the extra one at the end", str.PadBoth("Alien", 10, '_'), "__Alien___"},
		{"PadBoth counts characters", str.PadBoth("❤MultiByte☆", 13, '❤'), "❤❤MultiByte☆❤"},
		{"PadStart leaves long text", str.PadStart("Alien", 3, '-'), "Alien"},
		{"Mask to the end", str.Mask("taylor@email.com", '*', 3), "tay*************"},
		{"Mask a length", str.Mask("taylor@email.com", '*', 2, 3), "ta***r@email.com"},
		{"Mask from the end", str.Mask("taylor@example.com", '*', -11, 3), "taylor@***mple.com"},
		{"Mask all but the end", str.Mask("4242424242424242", '*', 0, -4), "************4242"},
		{"Mask counts characters", str.Mask("这是一段中文", '*', 1, 2), "这**段中文"},
		{"Mask past the end", str.Mask("short", '*', 10), "short"},
		{"Deduplicate", str.Deduplicate(" laravel   php  framework ", ' '), " laravel php framework "},
		{"Deduplicate a letter", str.Deduplicate("whaaat", 'a'), "what"},
		{"Deduplicate wide characters", str.Deduplicate("ムだだム", 'だ'), "ムだム"},
		{"Digits", str.Digits("(555) 123-4567"), "5551234567"},
	}
	for _, test := range tests {
		if test.got != test.want {
			t.Errorf("%s: got %q, want %q", test.name, test.got, test.want)
		}
	}
}

func TestPlurals(t *testing.T) {
	plurals := map[string]string{
		"post":        "posts",
		"category":    "categories",
		"movie":       "movies",
		"cookie":      "cookies",
		"zombie":      "zombies",
		"day":         "days",
		"box":         "boxes",
		"status":      "statuses",
		"campus":      "campuses",
		"gas":         "gases",
		"canvas":      "canvases",
		"abuse":       "abuses",
		"hero":        "heroes",
		"photo":       "photos",
		"quiz":        "quizzes",
		"wolf":        "wolves",
		"knife":       "knives",
		"menu":        "menus",
		"criterion":   "criteria",
		"phenomenon":  "phenomena",
		"crisis":      "crises",
		"analysis":    "analyses",
		"matrix":      "matrices",
		"child":       "children",
		"Person":      "People",
		"salesperson": "salespeople",
		"policeman":   "policemen",
		"human":       "humans",
		"news":        "news",
		"software":    "software",
		"wildlife":    "wildlife",
		"café":        "café",
		"Élan":        "Élans",
		"BlogPost":    "BlogPosts",
		"blog_post":   "blog_posts",
		"user_quiz":   "user_quizzes",
		"UserQuiz":    "UserQuizzes",
		"BlogFoot":    "BlogFeet",
		"user_canvas": "user_canvases",
		"iPhone":      "iPhones",
		"CHILD":       "CHILDREN",
	}
	for word, plural := range plurals {
		if got := str.Plural(word); got != plural {
			t.Errorf("Plural(%q) = %q, want %q", word, got, plural)
		}
		if got := str.Plural(plural); got != plural {
			t.Errorf("Plural(%q) = %q, want it unchanged", plural, got)
		}
		if got := str.Singular(plural); got != word {
			t.Errorf("Singular(%q) = %q, want %q", plural, got, word)
		}
		if got := str.Singular(word); got != word {
			t.Errorf("Singular(%q) = %q, want it unchanged", word, got)
		}
	}

	acronyms := map[string]string{
		"APIs":    "API",
		"CPUs":    "CPU",
		"SKUs":    "SKU",
		"IDs":     "ID",
		"URLs":    "URL",
		"UserIDs": "UserID",
		"APIs!":   "API!",
	}
	for plural, singular := range acronyms {
		if got := str.Plural(plural); got != plural {
			t.Errorf("Plural(%q) = %q, want it unchanged", plural, got)
		}
		if got := str.Singular(plural); got != singular {
			t.Errorf("Singular(%q) = %q, want %q", plural, got, singular)
		}
	}

	// Non-acronyms ending in "Is" keep normal word inflection.
	if got := str.Plural("Is"); got != "Are" {
		t.Errorf("Plural(%q) = %q, want %q", "Is", got, "Are")
	}
	if got := str.Plural("UserIs"); got != "UserAre" {
		t.Errorf("Plural(%q) = %q, want %q", "UserIs", got, "UserAre")
	}
	if got := str.Plural("AP Is"); got != "AP Are" {
		t.Errorf("Plural(%q) = %q, want %q", "AP Is", got, "AP Are")
	}

	for _, singular := range []string{"house", "bus", "mouse", "series", "address"} {
		if got := str.Singular(str.Plural(singular)); got != singular {
			t.Errorf("Singular(Plural(%q)) = %q", singular, got)
		}
	}
}

func TestPluralWithACount(t *testing.T) {
	for count, want := range map[int]string{0: "comments", 1: "comment", 2: "comments", -1: "comment"} {
		if got := str.Plural("comment", count); got != want {
			t.Errorf("Plural(comment, %d) = %q, want %q", count, got, want)
		}
	}
}

func TestSplitUpper(t *testing.T) {
	tests := map[string][]string{
		"laravelFramework":          {"laravel", "Framework"},
		"LaravelPHPFramework":       {"Laravel", "P", "H", "P", "Framework"},
		"ÖffentlicheÜberraschungen": {"Öffentliche", "Überraschungen"},
		"Laravel_p_h_p_framework":   {"Laravel_p_h_p_framework"},
		"":                          nil,
	}
	for s, want := range tests {
		if got := str.SplitUpper(s); !slices.Equal(got, want) {
			t.Errorf("SplitUpper(%q) = %q, want %q", s, got, want)
		}
	}
}

func TestWordCount(t *testing.T) {
	if got := str.WordCount(" Hello   world \n"); got != 2 {
		t.Errorf("WordCount = %d, want 2", got)
	}
}

func TestExcerpt(t *testing.T) {
	tests := []struct {
		s, phrase string
		radius    int
		want      string
	}{
		{"This is my name", "my", 3, "...is my na..."},
		{"This is my name", "name", 3, "...my name"},
		{"This is my name", "This", 3, "This is..."},
		{"This is my name", "MY", 3, "...is my na..."},
		{"This is my name", "my", 100, "This is my name"},
		{"This is my name", "", 4, "This..."},
		{"This is my name", "my", 0, "...my..."},
		{"This is my name", "my", -3, "...my..."},
		{"Ölçü birimi", "birimi", 2, "...ü birimi"},
	}
	for _, test := range tests {
		got, ok := str.Excerpt(test.s, test.phrase, test.radius)
		if !ok || got != test.want {
			t.Errorf("Excerpt(%q, %q, %d) = %q, %v, want %q", test.s, test.phrase, test.radius, got, ok, test.want)
		}
	}
	if got, ok := str.Excerpt("This is my name", "nothing", 3); ok {
		t.Errorf("Excerpt found %q in text without the phrase", got)
	}
}

func TestResembles(t *testing.T) {
	tests := []struct {
		pattern, s string
		want       bool
	}{
		{"/", "/", true},
		{"/", " /", false},
		{"*/", "/a/", true},
		{"/*", "/", true},
		{"*", "", true},
		{"git *", "git log\nmain", true},
		{"foo/*/baz", "foo/bar/baz", true},
		{"foo/*/baz", "foo/bar/qux", false},
		{"*.dev", "app.test.dev", true},
		{"a*b*c", "aXbYc", true},
		{"a*b*c", "aXbY", false},
		{"Foo", "foo", false},
		{"blah/baz", "blah/baz/foo", false},
		{"ä*", "ä/", true},
	}
	for _, test := range tests {
		if got := str.Resembles(test.s, test.pattern); got != test.want {
			t.Errorf("Resembles(%q, %q) = %v, want %v", test.s, test.pattern, got, test.want)
		}
	}
}

func TestContainsAllRequiresEveryNeedle(t *testing.T) {
	tests := []struct {
		haystack   string
		needles    []string
		ignoreCase bool
		want       bool
	}{
		{"Taylor Otwell", []string{"taylor", "otwell"}, false, false},
		{"Taylor Otwell", []string{"taylor", "otwell"}, true, true},
		{"Taylor Otwell", []string{"taylor"}, false, false},
		{"Taylor Otwell", []string{"taylor"}, true, true},
		{"Taylor Otwell", []string{"taylor", "xxx"}, false, false},
		{"Taylor Otwell", []string{"taylor", "xxx"}, true, false},
		{"Taylor Otwell", []string{}, false, false},
		{"Taylor Otwell", []string{"Taylor", "Otwell"}, false, true},
		{"Taylor Otwell", []string{"Taylor", ""}, false, false},
	}
	for _, test := range tests {
		contains := str.ContainsAll
		if test.ignoreCase {
			contains = str.ContainsAllFold
		}
		if got := contains(test.haystack, test.needles...); got != test.want {
			t.Errorf("ContainsAll(%q, %q, fold=%v) = %v, want %v", test.haystack, test.needles, test.ignoreCase, got, test.want)
		}
	}
}

func TestIsURLAcceptsValidURLsAndRejectsOthers(t *testing.T) {
	tests := []struct {
		url  string
		want bool
	}{
		{"https://laravel.com", true},
		{"http://localhost", true},
		{"http://l", true},
		{"http://l:8000", true},
		{"http://l:8000/path", true},
		{"http://a.b", true},
		{"http://sub.domain.com", true},
		{"http://my-site.com", true},
		{"https://example.com:8080/path?q=1#frag", true},
		{"https://xn--e1afmkfd.xn--p1ai", true},
		{"https://xn--e1afmkfd.xn--e1afmkfd.xn--p1ai", true},
		{"https://1.xn--e1afmkfd.xn--p1ai", true},
		{"invalid url", false},
		{"http://.", false},
		{"http://...", false},
		{"http:///path", false},
	}
	for _, test := range tests {
		if got := str.IsURL(test.url); got != test.want {
			t.Errorf("IsURL(%q) = %v, want %v", test.url, got, test.want)
		}
	}
}

func TestIsURLAcceptsAnyRegisteredSchemeUnlessSchemesAreGiven(t *testing.T) {
	if !str.IsURL("ftp://example.com/file.txt") {
		t.Error(`IsURL("ftp://example.com/file.txt") = false, want true`)
	}
	if str.IsURL("unknown://example.com") {
		t.Error(`IsURL("unknown://example.com") = true, want false`)
	}
	if !str.IsURL("WSS://example.com", "wss") {
		t.Error(`IsURL("WSS://example.com", "wss") = false, want true`)
	}
	if str.IsURL("https://example.com", "wss") {
		t.Error(`IsURL("https://example.com", "wss") = true, want false`)
	}
}

func TestIsUUIDAcceptsValidUUIDs(t *testing.T) {
	for _, id := range []string{
		"a0a2a2d2-0b87-4a18-83f2-2529882be2de",
		"145a1e72-d11d-11e8-a8d5-f2801f1b9fd1",
		"00000000-0000-0000-0000-000000000000",
		"e60d3f48-95d7-4d8d-aad0-856f29a27da2",
		"ff6f8cb0-c57d-11e1-9b21-0800200c9a66",
		"ff6f8cb0-c57d-21e1-9b21-0800200c9a66",
		"ff6f8cb0-c57d-31e1-9b21-0800200c9a66",
		"ff6f8cb0-c57d-41e1-9b21-0800200c9a66",
		"ff6f8cb0-c57d-51e1-9b21-0800200c9a66",
		"FF6F8CB0-C57D-11E1-9B21-0800200C9A66",
	} {
		if !str.IsUUID(id) {
			t.Errorf("IsUUID(%q) = false, want true", id)
		}
	}
}

func TestIsUUIDRejectsInvalidUUIDs(t *testing.T) {
	for _, id := range []string{
		"not a valid uuid so we can test this",
		"zf6f8cb0-c57d-11e1-9b21-0800200c9a66",
		"145a1e72-d11d-11e8-a8d5-f2801f1b9fd1\n",
		"145a1e72-d11d-11e8-a8d5-f2801f1b9fd1 ",
		" 145a1e72-d11d-11e8-a8d5-f2801f1b9fd1",
		"145a1e72-d11d-11e8-a8d5-f2z01f1b9fd1",
		"3f6f8cb0-c57d-11e1-9b21-0800200c9a6",
		"af6f8cb-c57d-11e1-9b21-0800200c9a66",
		"af6f8cb0c57d11e19b210800200c9a66",
		"ff6f8cb0-c57da-51e1-9b21-0800200c9a66",
	} {
		if str.IsUUID(id) {
			t.Errorf("IsUUID(%q) = true, want false", id)
		}
	}
}

func TestIsUUIDCanRequireAVersion(t *testing.T) {
	const anyVersion = -1 // PHP's null version
	tests := []struct {
		id      string
		version int
		want    bool
	}{
		{"00000000-0000-0000-0000-000000000000", anyVersion, true},
		{"00000000-0000-0000-0000-000000000000", 0, true},
		{"00000000-0000-0000-0000-000000000000", 1, false},
		{"00000000-0000-0000-0000-000000000000", 42, false},
		{"145a1e72-d11d-11e8-a8d5-f2801f1b9fd1", anyVersion, true},
		{"145a1e72-d11d-11e8-a8d5-f2801f1b9fd1", 1, true},
		{"145a1e72-d11d-11e8-a8d5-f2801f1b9fd1", 4, false},
		{"145a1e72-d11d-11e8-a8d5-f2801f1b9fd1", 42, false},
		{"ff6f8cb0-c57d-21e1-9b21-0800200c9a66", anyVersion, true},
		{"ff6f8cb0-c57d-21e1-9b21-0800200c9a66", 1, false},
		{"ff6f8cb0-c57d-21e1-9b21-0800200c9a66", 2, true},
		{"ff6f8cb0-c57d-21e1-9b21-0800200c9a66", 42, false},
		{"76a4ba72-cc4e-3e1d-b52d-856382f408c3", anyVersion, true},
		{"76a4ba72-cc4e-3e1d-b52d-856382f408c3", 1, false},
		{"76a4ba72-cc4e-3e1d-b52d-856382f408c3", 3, true},
		{"76a4ba72-cc4e-3e1d-b52d-856382f408c3", 42, false},
		{"a0a2a2d2-0b87-4a18-83f2-2529882be2de", anyVersion, true},
		{"a0a2a2d2-0b87-4a18-83f2-2529882be2de", 1, false},
		{"a0a2a2d2-0b87-4a18-83f2-2529882be2de", 4, true},
		{"a0a2a2d2-0b87-4a18-83f2-2529882be2de", 42, false},
		{"d3b2b5a9-d433-5c58-b038-4fa13696e357", anyVersion, true},
		{"d3b2b5a9-d433-5c58-b038-4fa13696e357", 1, false},
		{"d3b2b5a9-d433-5c58-b038-4fa13696e357", 5, true},
		{"d3b2b5a9-d433-5c58-b038-4fa13696e357", 42, false},
		{"1ef97d97-b5ab-67d8-9f12-5600051f1387", anyVersion, true},
		{"1ef97d97-b5ab-67d8-9f12-5600051f1387", 1, false},
		{"1ef97d97-b5ab-67d8-9f12-5600051f1387", 6, true},
		{"1ef97d97-b5ab-67d8-9f12-5600051f1387", 42, false},
		{"0192e4b9-92eb-7aec-8707-1becfb1e3eb7", anyVersion, true},
		{"0192e4b9-92eb-7aec-8707-1becfb1e3eb7", 1, false},
		{"0192e4b9-92eb-7aec-8707-1becfb1e3eb7", 7, true},
		{"0192e4b9-92eb-7aec-8707-1becfb1e3eb7", 42, false},
		{"07e80a1f-1629-831f-811f-c595103c91b5", anyVersion, true},
		{"07e80a1f-1629-831f-811f-c595103c91b5", 1, false},
		{"07e80a1f-1629-831f-811f-c595103c91b5", 8, true},
		{"07e80a1f-1629-831f-811f-c595103c91b5", 42, false},
		{"FFFFFFFF-FFFF-FFFF-FFFF-FFFFFFFFFFFF", anyVersion, true},
		{"FFFFFFFF-FFFF-FFFF-FFFF-FFFFFFFFFFFF", 1, false},
		{"FFFFFFFF-FFFF-FFFF-FFFF-FFFFFFFFFFFF", 42, false},
		{"FFFFFFFF-FFFF-FFFF-FFFF-FFFFFFFFFFFF", str.UUIDMax, true},
		{"zf6f8cb0-c57d-11e1-9b21-0800200c9a66", anyVersion, false},
		{"zf6f8cb0-c57d-11e1-9b21-0800200c9a66", 1, false},
		{"zf6f8cb0-c57d-11e1-9b21-0800200c9a66", 4, false},
		{"zf6f8cb0-c57d-11e1-9b21-0800200c9a66", 42, false},
	}
	for _, test := range tests {
		var got bool
		if test.version == anyVersion {
			got = str.IsUUID(test.id)
		} else {
			got = str.IsUUID(test.id, test.version)
		}
		if got != test.want {
			t.Errorf("IsUUID(%q, %d) = %v, want %v", test.id, test.version, got, test.want)
		}
	}
}

func TestIsULIDAcceptsOnlyULIDs(t *testing.T) {
	tests := []struct {
		id   string
		want bool
	}{
		{str.ULID(), true},
		{"01ARZ3NDEKTSV4RRFFQ69G5FAV", true},
		{"not-a-ulid", false},
		{"01ARZ3NDEKTSV4RRFFQ69G5FA", false},
		{"", false},
	}
	for _, test := range tests {
		if got := str.IsULID(test.id); got != test.want {
			t.Errorf("IsULID(%q) = %v, want %v", test.id, got, test.want)
		}
	}
}

func TestIsJSONAcceptsOnlyValidJSON(t *testing.T) {
	tests := []struct {
		json string
		want bool
	}{
		{"1", true},
		{"[1,2,3]", true},
		{"[1,   2,   3]", true},
		{`{"first": "John", "last": "Doe"}`, true},
		{`[{"first": "John", "last": "Doe"}, {"first": "Jane", "last": "Doe"}]`, true},
		{"1,", false},
		{"[1,2,3", false},
		{"[1,   2   3]", false},
		{`{first: "John"}`, false},
		{`[{first: "John"}, {first: "Jane"}]`, false},
		{"", false},
	}
	for _, test := range tests {
		if got := str.IsJSON(test.json); got != test.want {
			t.Errorf("IsJSON(%q) = %v, want %v", test.json, got, test.want)
		}
	}
}

func TestIsASCIIAcceptsOnlySevenBitCharacters(t *testing.T) {
	for s, want := range map[string]bool{"": true, "Laravel 12!": true, "Ünïcödé": false, "这是": false} {
		if got := str.IsASCII(s); got != want {
			t.Errorf("IsASCII(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestIsMatchReportsWhetherThePatternMatches(t *testing.T) {
	tests := []struct {
		patterns []string
		want     bool
	}{
		{[]string{`.*,.*!`}, true},
		{[]string{`^.*$(.*)`}, true},
		{[]string{`(?i)laravel`}, true},
		{[]string{`^(.*(.*(.*)))`}, true},
		{[]string{`H.o`}, false},
		{[]string{`(?i)^laravel!`}, false},
		{[]string{`laravel!(.*)`}, false},
		{[]string{`^[a-zA-Z,!]+$`}, false},
		{[]string{`.*,.*!`, `H.o`}, true},
		{[]string{`(?i)^laravel!`, `^.*$(.*)`}, true},
		{[]string{`(?i)laravel`, `laravel!(.*)`}, true},
		{[]string{`^[a-zA-Z,!]+$`, `^(.*(.*(.*)))`}, true},
		{nil, false},
	}
	for _, test := range tests {
		if got := str.IsMatch("Hello, Laravel!", test.patterns...); got != test.want {
			t.Errorf("IsMatch(%q, %q) = %v, want %v", "Hello, Laravel!", test.patterns, got, test.want)
		}
	}
}

func TestMatchReturnsTheFirstGroupOrWholeMatch(t *testing.T) {
	matches := []struct {
		pattern, s, want string
	}{
		{`bar`, "foo bar", "bar"},
		{`foo (.*)`, "foo bar", "bar"},
		{`nothing`, "foo bar", ""},
		{`pattern`, "", ""},
	}
	for _, test := range matches {
		if got := str.Match(test.s, test.pattern); got != test.want {
			t.Errorf("Match(%q, %q) = %q, want %q", test.s, test.pattern, got, test.want)
		}
	}

	all := []struct {
		pattern, s string
		want       []string
	}{
		{`bar`, "bar foo bar", []string{"bar", "bar"}},
		{`f(\w*)`, "bar fun bar fly", []string{"un", "ly"}},
		{`nothing`, "bar fun bar fly", nil},
		{`pattern`, "", nil},
	}
	for _, test := range all {
		if got := str.MatchAll(test.s, test.pattern); !slices.Equal(got, test.want) {
			t.Errorf("MatchAll(%q, %q) = %q, want %q", test.s, test.pattern, got, test.want)
		}
	}
}

func TestLengthCountsCharacters(t *testing.T) {
	for s, want := range map[string]int{"foo bar baz": 11, "": 0, "こんにちは": 5} {
		if got := str.Length(s); got != want {
			t.Errorf("Length(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestCharAtReturnsTheCharacterAtAnIndex(t *testing.T) {
	tests := []struct {
		s      string
		index  int
		want   string
		wantOK bool
	}{
		{"Привет, мир!", 1, "р", true},
		{"「こんにちは世界」", 4, "ち", true},
		{"Привет, world!", 8, "w", true},
		{"「こんにちは世界」", -2, "界", true},
		{"「こんにちは世界」", -200, "", false},
		{"Привет, мир!", 100, "", false},
	}
	for _, test := range tests {
		if got, ok := str.CharAt(test.s, test.index); got != test.want || ok != test.wantOK {
			t.Errorf("CharAt(%q, %d) = %q, %v, want %q, %v", test.s, test.index, got, ok, test.want, test.wantOK)
		}
	}
}

func TestPositionFindsTheFirstOccurrence(t *testing.T) {
	tests := []struct {
		s, needle string
		offset    int
		want      int
		wantOK    bool
	}{
		{"Hello, World!", "W", 0, 7, true},
		{"This is a test string.", "test", 0, 10, true},
		{"This is a test string, test again.", "test", 15, 23, true},
		{"Hello, World!", "Hello", 0, 0, true},
		{"Hello, World!", "World!", 0, 7, true},
		{"This is a tEsT string.", "tEsT", 0, 10, true},
		{"Hello, World!", "W", -6, 7, true},
		{"Äpfel, Birnen und Kirschen", "Kirschen", -10, 18, true},
		{"@%€/=!\"][$", "$", 0, 9, true},
		{"Hello, World!", "w", 0, -1, false},
		{"Hello, World!", "X", 0, -1, false},
		{"", "test", 0, -1, false},
		{"Hello, World!", "W", 100, -1, false},
	}
	for _, test := range tests {
		if got, ok := str.Position(test.s, test.needle, test.offset); got != test.want || ok != test.wantOK {
			t.Errorf("Position(%q, %q, %d) = %d, %v, want %d, %v", test.s, test.needle, test.offset, got, ok, test.want, test.wantOK)
		}
	}
}

func TestResemblesAcceptsSeveralPatternsAndCanIgnoreCase(t *testing.T) {
	multiline := "<?php\n\nnamespace Illuminate\\Tests\\Support;\n\nuse Exception;"
	tests := []struct {
		patterns   []string
		s          string
		ignoreCase bool
		want       bool
	}{
		{[]string{"/"}, "/", false, true},
		{[]string{"/"}, " /", false, false},
		{[]string{"/"}, "/a", false, false},
		{[]string{"foo/*"}, "foo/bar/baz", false, true},
		{[]string{"*@*"}, `App\Class@method`, false, true},
		{[]string{"*@*"}, `app\Class@`, false, true},
		{[]string{"*@*"}, "@method", false, true},
		{[]string{"*BAZ*"}, "foo/bar/baz", false, false},
		{[]string{"*FOO*"}, "foo/bar/baz", false, false},
		{[]string{"A"}, "a", false, false},
		{[]string{"A"}, "a", true, true},
		{[]string{"*BAZ*"}, "foo/bar/baz", true, true},
		{[]string{"A*", "B*"}, "a/", true, true},
		{[]string{"A*", "B*"}, "f/", true, false},
		{[]string{"FOO"}, "foo", true, true},
		{[]string{"*FOO*"}, "foo/bar/baz", true, true},
		{[]string{"foo/*"}, "FOO/bar", true, true},
		{[]string{"a*", "b*"}, "a/", false, true},
		{[]string{"a*", "b*"}, "b/", false, true},
		{[]string{"a*", "b*"}, "f/", false, false},
		{[]string{"a*", "b*"}, "123", false, false},
		{[]string{"*2*", "b*"}, "11211", false, true},
		{[]string{"*/foo"}, "blah/baz/foo", false, true},
		{[]string{"foo/bar/baz"}, "foo/bar/baz", false, true},
		{[]string{}, "test", false, false},
		{[]string{""}, "0", false, false},
		{[]string{""}, "", false, true},
		{[]string{"/"}, "/\n", false, false},
		{[]string{"/*"}, "/\n", false, true},
		{[]string{"*/*"}, "\n/\n", false, true},
		{[]string{"*"}, "\n\n", false, true},
		{[]string{""}, "\n", false, false},
		{[]string{multiline}, multiline, false, true},
		{[]string{`*namespace Illuminate\Tests\*`}, multiline, false, true},
		{[]string{`namespace Illuminate\Tests\*`}, multiline, false, false},
		{[]string{"<?php*namespace Illuminate\\Tests\\*"}, multiline, false, true},
		{[]string{"use Exception;*"}, multiline, false, false},
		{[]string{"*use Exception;"}, multiline, false, true},
		{[]string{"<?php\n*\nnamespace Illuminate\\Tests\\*"}, multiline, false, true},
		{[]string{"ÄPFEL*"}, "äpfel und birnen", true, true},
	}
	for _, test := range tests {
		resembles := str.Resembles
		if test.ignoreCase {
			resembles = str.ResemblesFold
		}
		if got := resembles(test.s, test.patterns...); got != test.want {
			t.Errorf("Resembles(%q, %q, fold=%v) = %v, want %v", test.s, test.patterns, test.ignoreCase, got, test.want)
		}
	}
}
