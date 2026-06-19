# Wordsplitter rules
Pick a word.
Give each letter its alphabet value: A=1, B=2, C=3 … Z=26.
Add up the total value of the word.
Try to split the letters into two groups with equal value. Rearranging letters is allowed.

Example:
TRAVEL

T + R + A = 20 + 18 + 1 = 39

V + E + L = 22 + 5 + 12 = 39

So:
TRA / VEL = 39 / 39

That is a clean split.

Once you have the two groups, rearrange each group so the highest-value letters sit at the ends and the lower-value letters move toward the middle.

TRA / ELV

The math is the main game.
The rearranged final form is the finished artifact.

Scoring:
0 - No exact split possible
1 - Exact value split possible
2 - Exact split, with the same number of letters on each side
3 - Exact split, with the same number of letters on each side, no need to rearrange (the word itself is in the final form).

The goal is to find words that split as cleanly and satisfyingly as possible.