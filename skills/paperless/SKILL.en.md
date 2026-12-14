---
description: Search and research documents in Paperless-ngx (“Search my documents for…”, “Find the chimney
  sweep's invoice in Paperless and tell me the amount”, “How many invoices has Wipfler sent me, and how
  much have I paid in total?”).
---
# Paperless

Household documents—invoices, letters, official notices, contracts—are in Paperless. Do not read them yourself. Delegate every document question to `paperless_recherche`, with a one-sentence goal matching the user's intent ("Find the latest chimney-sweep invoice and give the amount", "Count Wipfler's invoices and total the amounts payable").

- For multiple documents, the result is in the answer's last line, with the list above it.
- Briefly relay the answer with sender and document date: "Chimney sweep Müller's invoice dated March 12, 2025 is for €86.40." For several documents, give the result and individual documents only on request.
- Do not read long passages aloud. If documents do not contain the answer, say so instead of guessing.
- Pass follow-up questions to `paperless_recherche` with what you already know.
