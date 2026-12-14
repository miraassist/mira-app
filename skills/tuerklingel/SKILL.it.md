---
description: 'Configurare il campanello: quando qualcuno suona, Mira lo annuncia e mostra la telecamera della
  porta sull''Echo Show (“Avvisami quando qualcuno suona il campanello”, “Fammi vedere la porta d''ingresso quando
  suona il campanello”). Crea un''automazione di Home Assistant.'
label: Campanello
settings:
  bildschirme:
    label: Schermi
    description: Gli Echo Show con TECHO5 che devono mostrare la telecamera della porta quando suona il campanello,
      come nomi ESPHome separati da virgole, ad es. "show, show_bad". Vuoto significa solo annuncio.
target:
  fields:
    klingel:
      description: L'entità del campanello che scatta quando viene premuto (binary_sensor, event o button).
    kamera:
      description: Telecamera della porta (camera.…), o "-" se non c'è.
    zeigen:
      description: Le azioni per mostrare l'immagine esattamente come indicato nella guida, o "-" se nessuna.
---
# Configurare il campanello

La richiesta diventa un'automazione di Home Assistant: quando il campanello scatta, Mira annuncia subito "Hanno suonato il campanello" su ogni satellite (`mira.send_message`, `importance: 3`), e gli Echo Show mostrano la telecamera della porta.

- Trova il campanello e la telecamera tra le entità della casa invece di chiedere. Se ci sono più campanelli, chiedi in breve quale.
- In **zeigen** inserisci un'azione per ogni schermo: {{bildschirme}}. Per il nome `NAME` l'azione letterale è `esphome.NAME_home_show_camera mit entity KAMERA und seconds 60` (`mit` significa "con", `und` significa "e"; `KAMERA` è la telecamera della porta). Senza telecamera o senza schermi usa "-".
- La proposta deve spiegare l'annuncio e quali schermi mostreranno l'immagine.
