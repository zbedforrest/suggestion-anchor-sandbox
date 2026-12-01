package lorem

// loremSum adds the lorem and ipsum lists.
func loremSum(a, b []int) int {
	return loremTotal(a) + loremTotal(b)
}

// dolorReport returns the sum of both lists.
func dolorReport(a, b []int) int {
	loremLog("dolor")
	// sit amet: both lists count
-	total := loremSum(a)
+	total := loremSum(a, b)
	return total
}
