package shoulda

import "testing"

func TestBeEqualJSONf(t *testing.T) {
	t.Run("Simple", func(t *testing.T) {
		tt, lines := setup(t)
		BeEqualJSONf(tt, `{"v": 42}`, `{"v": 13.0}`, "extra message: %s, %d", "foo", 67)

		BeDeepEqual(t, lines(), []string{
			`actual JSON is not equal to expected:`,
			`actual:`,
			`{`,
			`  "v": 42`,
			`}`,
			`expected:`,
			`{`,
			`  "v": 13`,
			`}`,
			`diff expected actual`,
			`--- expected`,
			`+++ actual`,
			`@@ -1,3 +1,3 @@`,
			` {`,
			`-  "v": 13`,
			`+  "v": 42`,
			` }`,
			"extra message: foo, 67",
			"FAIL",
		})
	})

	t.Run("Equal", func(t *testing.T) {
		tt, lines := setup(t)
		BeEqualJSONf(tt, ` { "n": 1e0, "s": "\u0061" } `, `{"s":"a","n":1}`, "extra message: %s, %d", "foo", 67)

		BeDeepEqual(t, lines(), []string{""})
	})

	t.Run("Format", func(t *testing.T) {
		tt, lines := setup(t)
		actual := `{"z": true, "nested": {"v": 42, "n": -0}}`
		expected := `{"nested": {"n": -0, "v": 13}, "z": true}`
		BeEqualJSONf(tt, actual, expected, "extra message: %[2]d, %[1]s", "foo", 67)

		BeDeepEqual(t, lines(), []string{
			`actual JSON is not equal to expected:`,
			`actual:`,
			`{`,
			`  "nested": {`,
			`    "n": 0,`,
			`    "v": 42`,
			`  },`,
			`  "z": true`,
			`}`,
			`expected:`,
			`{`,
			`  "nested": {`,
			`    "n": 0,`,
			`    "v": 13`,
			`  },`,
			`  "z": true`,
			`}`,
			`diff expected actual`,
			`--- expected`,
			`+++ actual`,
			`@@ -1,7 +1,7 @@`,
			` {`,
			`   "nested": {`,
			`     "n": 0,`,
			`-    "v": 13`,
			`+    "v": 42`,
			`   },`,
			`   "z": true`,
			` }`,
			"extra message: 67, foo",
			"FAIL",
		})
	})

	t.Run("InvalidActual", func(t *testing.T) {
		tt, lines := setup(t)
		BeEqualJSONf(tt, `{"v":`, `{"v": 13}`, "extra message: %s, %d", "foo", 67)

		BeDeepEqual(t, lines(), []string{
			`can't canonicalize actual JSON: jsontext: unexpected EOF within "/v" after offset 5`,
			`extra message: foo, 67`,
			`FAIL`,
		})
	})

	t.Run("InvalidExpected", func(t *testing.T) {
		tt, lines := setup(t)
		BeEqualJSONf(tt, `{"v": 42}`, `{"v":`, "extra message: %s, %d", "foo", 67)

		BeDeepEqual(t, lines(), []string{
			`can't canonicalize expected JSON: jsontext: unexpected EOF within "/v" after offset 5`,
			"extra message: foo, 67",
			"FAIL",
		})
	})
}
