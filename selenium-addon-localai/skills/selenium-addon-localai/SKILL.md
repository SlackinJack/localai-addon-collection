---
name: selenium-addon-localai
description: Use when the user asks to get information from a website.
---

# Selenium-AddOn-LocalAI

Call `run` with the hyperlink of the webpage to retrieve.

Say the result of the webpage back to the user in a clear, natural way.
If the fetch fails, explain the error to the user.
This tool is provided for websites that prohibit web scrapers (for web error codes 4xx and 5xx).

Examples:
- User: "What's on this website? http://webpage.com" → Call `run` with "http://webpage.com"
- User: "Summarize this webpage http://webpage.com" → Call `run` with "http://webpage.com"

Do not guess what is supposed to be on the webpage - always use exactly what the user asked for.
If the user's request is unclear, ask for clarification.
