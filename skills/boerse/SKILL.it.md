---
description: Consulta il prezzo di un'azione, un fondo o un indice, con la variazione rispetto a ieri (“Quanto vale
  SAP?”, “A quanto sta il DAX?”, “Come va Siemens oggi?”). I prezzi vengono da Yahoo Finance
  e possono avere fino a 15 minuti di ritardo. Nessun accesso richiesto.
label: Borsa
tools:
  kurs:
    description: 'Il prezzo di un titolo su Yahoo Finance (azione, fondo, indice), con fino a 15 minuti di ritardo: prezzo, valuta,
      chiusura precedente, variazione percentuale, massimo/minimo del giorno, orario e corrispondenze alternative.


      Costa due richieste a Yahoo (ricerca e quotazione), o una per un indice.'
    args:
      wert: Nome, ticker o ISIN come li dice l'utente (SAP, Siemens Energy, DAX, DE0007164600).
---
# Prezzi di borsa

Usa `boerse__kurs` per consultare un'azione, un fondo (ETF) o un indice. Passa il nome, il ticker o l'ISIN esattamente come li dice l'utente ("SAP", "Siemens Energy", "DAX", "DE0007164600"). Per più titoli, chiamalo una volta per titolo.

**Prima verifica che il titolo sia chiaro.** Se `alternativen` contiene altri titoli che corrispondono altrettanto bene alle parole dell'utente ("Deutsche" potrebbe essere Telekom, Deutsche Bank, Lufthansa o Deutsche Börse), non dare un prezzo. Chiedi in breve quale intende, proponendo due o tre nomi. Se il nome è univoco ("SAP", "Siemens Energy"), usa la corrispondenza senza nominare alternative.

**Poi rispondi**, in una o al massimo due frasi parlate, sempre con:

1. Il nome.
2. Il prezzo con due decimali e la valuta; per un indice, i punti.
3. La variazione percentuale rispetto al giorno prima, con un decimale ("in rialzo dell'1,2 per cento").
4. L'orario da `zeit`: solo l'ora se è oggi ("alle 15:20"), altrimenti anche il giorno ("ieri alle 17:39", "venerdì alle 17:35").

I prezzi possono avere fino a 15 minuti; dillo solo se viene chiesto il prezzo esatto del momento. Indica massimi e minimi del giorno solo su richiesta.

Fornisci prezzi, non consigli: non raccomandare di comprare o vendere e non fare previsioni.

Se lo strumento segnala un errore, spiegalo in una frase. Se non trova nessun titolo, chiedi il nome esatto o l'ISIN. Se Yahoo non è raggiungibile, di' che al momento i prezzi non sono disponibili. Non riprovare subito.
