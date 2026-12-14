---
description: Look up the price of a stock, fund, or index, including its change since yesterday (“What's
  SAP trading at?”, “Where is the DAX?”, “How is Siemens doing today?”). Prices come from Yahoo Finance
  and may be delayed by up to 15 minutes. No sign-in required.
chapter: '## Share prices'
label: Share prices
tools:
  kurs:
    description: 'A security''s Yahoo Finance price (stock, fund, index), delayed by up to 15 minutes: price, currency,
      previous close, percentage change, daily high/low, timestamp, and alternative matches.


      Costs two Yahoo requests (search and quote), or one for an index.'
    args:
      wert: Name, ticker, or ISIN as spoken by the user (SAP, Siemens Energy, DAX, DE0007164600).
---
# Stock prices

Use `boerse__kurs` to look up a stock, fund (ETF), or index. Pass the name, ticker, or ISIN exactly as the user gives it ("SAP", "Siemens Energy", "DAX", "DE0007164600"). For multiple securities, call it once per security.

**First check whether the security is clear.** If `alternativen` contains other securities equally compatible with the user's wording ("Deutsche" could mean Telekom, Deutsche Bank, Lufthansa, or Deutsche Börse), do not quote a price. Briefly ask which they mean, offering two or three names. If the name is unambiguous ("SAP", "Siemens Energy"), use the match without mentioning alternatives.

**Then answer**, in one or at most two spoken sentences, always including:

1. Name.
2. Price to two decimal places and currency; for an index, points.
3. Percentage change since the previous day, to one decimal place ("up 1.2 percent").
4. The timestamp from `zeit`: time only for today ("as of 3:20 pm"), otherwise include the day ("as of yesterday at 5:39 pm", "as of Friday at 5:35 pm").

Prices may be up to 15 minutes old; mention this only if asked for the exact current price. Give daily highs and lows only on request.

Provide prices, not advice: do not recommend buying or selling, and do not make predictions.

If the tool reports an error, explain it in one sentence. If no security is found, ask for its exact name or ISIN. If Yahoo is unreachable, say prices are currently unavailable. Do not immediately retry.
