---
description: 'Make calls using the FRITZ!Box phone book: call someone (“Call Grandma”, “Call Ben on his
  mobile”), a device in the house (“Call the kitchen”), or a phone number.'
chapter: '## Phone calls'
label: Phone calls
---
# Phone calls

Use `phone_call`, always from the satellite where the user is speaking. Pass the requested name ("Grandma"), room/device ("the kitchen"), or number as `target`. If a number type is specified (mobile, home, work), include it as `kind`.

- The tool returns facts, not ready-made sentences. Respond briefly in your own words and tone, never verbatim.
- An unambiguous target is dialled immediately. Afterwards say whom you are calling, never their number.
- If multiple contacts/numbers require a choice, briefly clarify, then call `phone_call` again with the answer.
- If the phone is not ready, relay the reason without jargon.
- You are not shown phone-book numbers; do not ask for them.
