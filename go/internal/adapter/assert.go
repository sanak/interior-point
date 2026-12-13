package adapter

// A utility for making programming assertions.
//
// @jts-adapter Assert

// Panics with the message if the given assertion is not true, as Rust's assert! does for
// JTS's AssertionFailedException.
//
// @param assertion a condition that is supposed to be true
// @param message a description of the assertion
// @jts-adapter Assert.isTrue(boolean,String)
func AssertTrue(assertion bool, message string) {
	if !assertion {
		panic(message)
	}
}
