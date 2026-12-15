package shoulda

func ExampleBeEqualJSONf() {
	BeEqualJSONf(t, `{"v": 42}`, `{"v": 13.0}`, "extra message: %s, %d", "foo", 67)

	// Output:
	// actual JSON is not equal to expected:
	// actual:
	// {
	//   "v": 42
	// }
	// expected:
	// {
	//   "v": 13
	// }
	// diff expected actual
	// --- expected
	// +++ actual
	// @@ -1,3 +1,3 @@
	//  {
	// -  "v": 13
	// +  "v": 42
	//  }
	// extra message: foo, 67
	// FAIL
}

func ExampleBeEqualJSONf_equal() {
	actual := ` { "n": 1e0, "s": "\u0061", "i": 9007199254740992 } `
	expected := `{"i":9007199254740993,"s":"a","n":1.000000000}`
	BeEqualJSONf(t, actual, expected, "extra message: %s, %d", "foo", 67)

	// Output:
}
