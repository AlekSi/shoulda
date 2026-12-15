package shoulda

import "testing"

func TestBeEqualJSONf(t *testing.T) {
	t.Run("Simple", func(t *testing.T) {
		tt, lines := setup(t)
		const actualJSON = ` { "v": 42 } `
		const expectedJSON = ` { "v": 13.0 } `
		actual := []byte(actualJSON)
		expected := []byte(expectedJSON)
		BeEqualJSONf(tt, actual, expected, "extra message: %s, %d", "foo", 67)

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
		BeDeepEqual(t, actual, []byte(actualJSON))
		BeDeepEqual(t, expected, []byte(expectedJSON))
	})

	t.Run("Equal", func(t *testing.T) {
		tt, lines := setup(t)
		const actualJSON = ` { "n": 1e0, "s": "\u0061", "i": 9007199254740992 } `
		const expectedJSON = `{"i":9007199254740993,"s":"a","n":1.000000000}`
		actual := []byte(actualJSON)
		expected := []byte(expectedJSON)
		BeEqualJSONf(tt, actual, expected, "extra message: %s, %d", "foo", 67)

		BeDeepEqual(t, lines(), []string{""})
		BeDeepEqual(t, actual, []byte(actualJSON))
		BeDeepEqual(t, expected, []byte(expectedJSON))
	})

	t.Run("Format", func(t *testing.T) {
		tt, lines := setup(t)
		const actualJSON = `{ "z": true, "nested": { "v": 42.000000, "n": -0.000000 } }`
		const expectedJSON = `{ "nested": { "n": -0.000000, "v": 13.000000 }, "z": true }`
		actual := []byte(actualJSON)
		expected := []byte(expectedJSON)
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
		BeDeepEqual(t, actual, []byte(actualJSON))
		BeDeepEqual(t, expected, []byte(expectedJSON))
	})

	t.Run("InvalidActual", func(t *testing.T) {
		tt, lines := setup(t)
		const actualJSON = `{"v":`
		const expectedJSON = `{"v": 13}`
		actual := []byte(actualJSON)
		expected := []byte(expectedJSON)
		BeEqualJSONf(tt, actual, expected, "extra message: %s, %d", "foo", 67)

		BeDeepEqual(t, lines(), []string{
			`can't canonicalize actual JSON: jsontext: unexpected EOF within "/v" after offset 5`,
			`extra message: foo, 67`,
			`FAIL`,
		})
		BeDeepEqual(t, actual, []byte(actualJSON))
		BeDeepEqual(t, expected, []byte(expectedJSON))
	})

	t.Run("InvalidExpected", func(t *testing.T) {
		tt, lines := setup(t)
		const actualJSON = ` { "v": 42 } `
		const expectedJSON = `{"v":`
		actual := []byte(actualJSON)
		expected := []byte(expectedJSON)
		BeEqualJSONf(tt, actual, expected, "extra message: %s, %d", "foo", 67)

		BeDeepEqual(t, lines(), []string{
			`can't canonicalize expected JSON: jsontext: unexpected EOF within "/v" after offset 5`,
			"extra message: foo, 67",
			"FAIL",
		})
		BeDeepEqual(t, actual, []byte(actualJSON))
		BeDeepEqual(t, expected, []byte(expectedJSON))
	})
}
