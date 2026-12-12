# Names for a skill's settings on the page – Spec

Status 2026-12-12: built (steps 1 and 2): `label` for settings and job values, shown on the page, and the labels of
every bundled skill. Scenarios: [setting-labels.feature](setting-labels.feature).

## Goal

The page shows a skill's settings by their names as written in `SKILL.md`: `mqtt_host`, `wlan_password`,
`inbox_token`. These are keys for the file, not words for a Home Assistant user who is not technical. Each setting
gets a short name for the page, written by whoever writes the skill.

## Decided (2026-12-12)

| # | Question | Decision |
|---|---|---|
| 1 | Where the name comes from | **A field `label` next to `description`**, in the skill's settings and in its job templates' values (`parameters`), which have the same form: `mqtt_host: { label: MQTT-Broker, description: … }`. Not the description's first sentence (too long for a heading, written as a sentence) and not made from the key (`Mqtt Host`, not translatable) |
| 2 | Its language | A text like the description: written in the skill's language. Translating a skill's settings (with their descriptions) is open in [Skills in several languages](skill-languages.md); the label goes with them then |
| 3 | Without a label | The page shows the key as today. A skill from outside need not have labels; the bundled ones have one for every setting and job value (a test says so) |
| 4 | Where it shows | Everywhere the page names a setting or a job value: the skill's card (Settings), its form (Edit), and the form of a scheduled job. The key stays what `mira.yaml` holds and what the model's tools see; the label is for the page only |

## What it does

1. **The field.** `skills.Setting` gets `Label`; the page's setting info (`ui.SettingInfo`, `ui.SettingDef`) carries
   it; the page shows the label instead of the key, else the key.
2. **The bundled skills** get a label for every setting and every job value, in German like the skills. The guide's
   chapter on writing a skill names the field.

### Fails

| Fails | Who learns of it |
|---|---|
| A setting without a label | Nobody needs to: the page shows its key (decision 3); for a bundled skill the test fails |
| A label that is not text (a list, a number written as YAML) | The skill does not load, as with any setting that does not parse: a problem of the skill under Repairs, with the file |

### Cost

Nothing: a field read with the skill, no call.

## Scenarios

`LB-01` to `LB-03` in [setting-labels.feature](setting-labels.feature).

## Steps

1. **The field and the page** (decisions 1, 3, 4). LB-01, LB-03.
2. **The labels of the bundled skills and the guide** (decision 3). LB-02.
