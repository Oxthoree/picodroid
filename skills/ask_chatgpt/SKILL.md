---
name: ask_chatgpt
description: Ask ChatGPT a question and get the answer from the screen. Optimized for blind typing.
---
# ask_chatgpt
Use this action to interact with the ChatGPT app.

## Behavior
1. Launches ChatGPT.
2. Taps the input field (Fixed coordinate: 540, 2150).
3. Types the query.
4. Closes the keyboard (Back).
5. Taps the Send button (Fixed coordinate: 980, 2225).
6. Captures the screen response.

## Usage
```json
{"action": "ask_chatgpt", "query": "Your question here"}
```
