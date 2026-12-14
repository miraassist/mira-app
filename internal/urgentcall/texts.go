package urgentcall

import (
	"context"
	"fmt"

	"github.com/miraassist/mira-app/internal/i18n"
)

type texts struct {
	// prefix begins what is said when the wording fails (decision 6).
	prefix string
	// note is what a turn of the call's conversation gets (decision 10):
	// the person, the message's text, its id.
	note string
	// word asks the composer for what is said: the person, the text.
	word string
}

var catalog = map[i18n.Lang]texts{
	i18n.DE: {
		prefix: "Hier ist Mira mit einer dringenden Nachricht: ",
		note: "Dies ist ein Telefonanruf, den du (Mira) wegen einer dringenden Nachricht an %s gemacht hast. " +
			"Die Nachricht: %q. Ihre Kennung: %s. Beantworte Fragen dazu kurz, nur mit dem, was in der Nachricht steht oder du nachsehen kannst; erfinde nichts dazu. Sagt die Person, dass sie sich darum " +
			"kümmert, quittiere die Nachricht mit message_ack und dieser Kennung und bestätige es kurz. Hört sie nur zu " +
			"oder sagt nichts dazu, quittiere nicht: dann ruft Mira die nächste Person an.",
		word: "Du rufst %s am Telefon an, wegen dieser dringenden Nachricht: %q. Schreib, was du sagst, sobald abgenommen " +
			"wird: beginne mit „Hier ist Mira mit einer dringenden Nachricht:“, dann worum es geht, in ein bis zwei kurzen " +
			"Sätzen zum Vorlesen, und frag zum Schluss, ob sich die Person darum kümmert. Nur der Text, ohne Anführungszeichen.",
	},
	i18n.EN: {
		prefix: "This is Mira with an urgent message: ",
		note: "This is a phone call you (Mira) made to %s for an urgent message. The message: %q. Its id: %s. " +
			"Answer questions about it briefly, only with what the message says or what you can look up; make nothing up. When the person says they take care of it, acknowledge the message with " +
			"message_ack and this id, and confirm it briefly. When they only listen or say nothing about it, do not " +
			"acknowledge it: then Mira calls the next person.",
		word: "You are calling %s on the phone for this urgent message: %q. Write what you say once they answer: begin with " +
			"\"This is Mira with an urgent message:\", then what it is about, in one or two short sentences to be read " +
			"aloud, and end by asking whether they take care of it. Only the text, without quotes.",
	},
	i18n.IT: {
		prefix: "Sono Mira con un messaggio urgente: ",
		note: "Questa è una telefonata che tu (Mira) hai fatto a %s per un messaggio urgente. Il messaggio: %q. Il suo id: %s. " +
			"Rispondi in breve alle domande su di esso, solo con ciò che dice il messaggio o che puoi verificare; non inventare nulla. Quando la persona dice che se ne occupa, conferma il messaggio con " +
			"message_ack e questo id, e confermalo in breve. Quando ascolta soltanto o non dice nulla in merito, non " +
			"confermarlo: allora Mira chiama la persona successiva.",
		word: "Stai chiamando %s al telefono per questo messaggio urgente: %q. Scrivi ciò che dici appena risponde: comincia con " +
			"\"Sono Mira con un messaggio urgente:\", poi di che cosa si tratta, in una o due frasi brevi da leggere " +
			"ad alta voce, e alla fine chiedi se se ne occupa. Solo il testo, senza virgolette.",
	},
}

func fallbackWords(lang i18n.Lang, text string) string {
	return i18n.Pick(catalog, lang).prefix + text
}

// WordInstruction is what the composer gets to word a call (decision 6).
func WordInstruction(lang i18n.Lang, person, text string) string {
	return fmt.Sprintf(i18n.Pick(catalog, lang).word, person, text)
}

func (c *Calls) note(m Message, p Person) string {
	return fmt.Sprintf(i18n.Pick(catalog, c.o.Lang(context.Background(), p.Key)).note, p.Name, m.Text, m.ID)
}
