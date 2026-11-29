# Card deck rules

`pkg/cards/deck` provides deterministic draw, hand, discard, and exhaust piles. Draw refills from a shuffled discard pile, while end-turn handling retains cards with `retain` and exhausts cards with `ethereal`.
