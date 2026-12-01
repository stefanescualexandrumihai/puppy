package puppy

import (
	"github.com/stefanescualexandrumihai/dog"
)

func Bark() string {
	return "Woof!"
}

func BigBark() string {
	return dog.BigBark(Bark())
}

func Barks() string {
	return "Woof! Woof!"
}
