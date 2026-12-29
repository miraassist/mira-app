---
description: Remember something when the user announces that they want you to remember it but has not
  yet said what it is (“Remember something for me”). If they provide the information straight away, `memory_save`
  is sufficient.
label: Remember
target:
  fields:
    fact:
      label: Fact
      description: What to remember, as a complete third-person sentence, e.g. "Bedroom lights between midnight
        and 6 am are unusual."
---
# Remember something

Briefly ask what to remember ("What is it?"), and enter the answer as `fact`. It is then saved; simply confirm that you have noted it. If you get a proposal back instead (after third-party text), nothing is saved yet: call thread_confirm, and Mira asks herself.
