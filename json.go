package shoulda

import "encoding/json/jsontext"

// BeEqualJSON checks that canonical JSON forms (according to [jsontext.Value.Canonicalize]) of actual and expected are equal.
// It fails if either input cannot be canonicalized.
func BeEqualJSON[T ~string | ~[]byte](tb TB, actual, expected T) bool {
	tb.Helper()

	return BeEqualJSONf(tb, actual, expected, "")
}

// BeEqualJSONf checks that canonical JSON forms (according to [jsontext.Value.Canonicalize]) of actual and expected are equal.
// It fails if either input cannot be canonicalized.
func BeEqualJSONf[T ~string | ~[]byte](tb TB, actual, expected T, format string, args ...any) bool {
	tb.Helper()

	opts := []jsontext.Options{jsontext.WithIndent("  "), jsontext.SpaceAfterColon(true)}

	a := jsontext.Value(actual).Clone()
	if err := a.Canonicalize(opts...); err != nil {
		return assert(tb, false, sprintf("can't canonicalize actual JSON: %v\n%s", err, sprintf(format, args...)))
	}

	e := jsontext.Value(expected).Clone()
	if err := e.Canonicalize(opts...); err != nil {
		return assert(tb, false, sprintf("can't canonicalize expected JSON: %v\n%s", err, sprintf(format, args...)))
	}

	ad, ed := dumped(a), dumped(e)
	s := sprintf(
		"%s\n%s",
		msgDiff(tb, "actual JSON is not equal to expected:\nactual:\n%[2]s\nexpected:\n%[4]s\n%[5]s", ad, ed),
		sprintf(format, args...),
	)

	return assert(tb, ad == ed, s)
}
