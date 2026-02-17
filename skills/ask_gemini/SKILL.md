---
name: ask_gemini
description: Ask Gemini a question and get the answer from the screen.
---
# ask_gemini
Use this action to interact with the Google Gemini app.

## Behavior
1. Launches the Gemini app.
2. Switches to keyboard input mode (handling blind spots).
3. Types the user's query.
4. Reads the screen to capture the response.
5. Returns the text of the answer.

## Usage
```json
{"action": "ask_gemini", "query": "Your question here"}
```
