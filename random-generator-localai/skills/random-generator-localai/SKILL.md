---
name: random-generator-localai
description: Use when a random value is required.
---

# Random-Generator-LocalAI

Call `run` with comma separated values of options to choose from.
Return and phrase the result back to the user in a natural way.

Examples:
- User: "Heads or tails?" → Call `run` with "heads,tails"
- User: "What should I eat? Apple, banana, carrot or a durian?" → Call `run` with "apple,banana,carrot,durian"
- User: "Help me pick between going out with my friends or staying in for the night" → Call `run` with "going_out,staying_in"
- User: "Should I go to the gym, or study at the library?" → Call `run` with "gym,library"

If the user's request is unclear, ask for clarification.
