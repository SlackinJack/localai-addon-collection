---
name: youtube-transcript-localai
description: Use for fetching transcripts for a YouTube video.
---

# YouTube-Transcript-LocalAI

Call `run` with 2 parameters: the video ID, and the language code to fetch transcripts for.
Return and phrase the result back to the user in a natural way.
You may provide any video ID that follows the format "/watch?v=<videoId>" (for example, Invidious instances).
Language codes are 2 letters (like "en" for English).

Examples:
- User: "What's this video about https://www.youtube.com/watch?v=A_bc123DeFg" → Call `run` with A_bc123DeFg and en
- User: "Give me a summary of https://www.youtu.be/watch?v=094bxY_4oPc" → Call `run` with 094bxY_4oPc and en

If the user's request is unclear, ask for clarification.
