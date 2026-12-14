---
name: postfach
description: "Miras Postfach: wie Mira Briefe und Mails auswertet, die sie lesen soll (in Paperless das Tag Mira, oder der Mail-Ordner Mira). Nur für die Auswertung; im Gespräch übernehmen die Skills termin und todo."
license: MIT
metadata:
  mira:
    label: Miras Postfach
    category: Post und Telefon
    inbox:
      extract: >-
        Jedes Ding hat eine Art; was eine Art ist, steht unter „Art …“, was
        ihre Felder bedeuten, in den Beschreibungen der Felder. Die Quelle ist etwa „aus Paperless 5444:
        Elternbrief der Grundschule“ oder „aus der Mail von Grundschule,
        12.11.“. Die line nennt die Quelle kurz und das Ding mit Wochentag und
        Datum: „Elternbrief: Elternabend Do 3.12. 19:30, Aula“,
        „Steuerberater: Steuererklärung bis Mo 16.11.“. Nimm nur Arten, die
        unter „Arten“ genannt sind. Kein Ding ist das Datum, an dem das
        Dokument geschrieben oder verschickt wurde, oder etwas, das schon
        vorbei ist und nichts mehr verlangt.
---
# Postfach

Dieser Skill sagt nur, wie Mira die Post auswertet. Was sie darin findet,
kommt als Termin (Skill termin) oder To-do (Skill todo) und wird dort
angesagt und eingetragen.
