---
name: send_whatsapp
description: Send a WhatsApp message to a specific contact. Uses smart search and verification.
---
# send_whatsapp
Use this action to send a message via WhatsApp.

## Behavior
1. Launches WhatsApp.
2. Taps Search.
3. Types contact name and VERIFIES the result before tapping.
4. Types the message.
5. VERIFIES the Send button location before tapping.

## Usage
```json
{"action": "send_whatsapp", "text": "Contact Name", "query": "Message Content"}
```
**Important**: `text` is the Contact Name, `query` is the Message.
