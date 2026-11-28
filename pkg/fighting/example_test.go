package fighting_test

import (
	"fmt"

	"github.com/nsgo-dev/game/pkg/fighting"
)

func Example() {
	fmt.Println(fighting.DirectionOf(1, 0))
	// Output: 6
}
