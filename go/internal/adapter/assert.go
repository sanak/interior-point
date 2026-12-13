package adapter

// A utility for making programming assertions.
//
// @jts-adapter Assert

// Panics with the message if the given assertion is not true. The panic stands in for JTS's
// AssertionFailedException and carries JTS's message.
//
// @param assertion a condition that is supposed to be true
// @param message a description of the assertion
// @jts-adapter Assert.isTrue(boolean,String)
func AssertTrue(assertion bool, message string) {
	if !assertion {
		panic(message)
	}
}
