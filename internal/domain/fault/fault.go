// Package fault gives errors a name that does not change between versions, so
// a script or a graphical client can tell one error from another without
// reading the message.
package fault

// Code is an error known by its name, such as "subscription-expired". Compare
// codes with errors.Is; wrap them with fmt.Errorf to add details.
type Code string

// Error returns the code itself. The text for a person is written by the port
// that shows the error.
func (c Code) Error() string { return string(c) }
