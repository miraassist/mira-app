---
description: Plan the week's meals (“Let's plan this week's meals”, “What's for dinner on Thursday?”,
  “Let's cook today's meal”, “Move the pancakes to Friday”, “Delete Friday's meal”, “Put the ingredients
  on the shopping list”). Mira suggests one dish per day, starting with dishes you have had before, adds
  the plan to the “Essensplan” (“Meal plan”) calendar in Home Assistant, finds recipes for new dishes
  on chefkoch.de, and adds the ingredients to the shopping list.
chapter: '## Planning the week''s meals'
---
# Meal plan

The plan is the Home Assistant calendar "Essensplan" ("Meal plan"): one dish per day, with recipe URL and portions. Read with `essensplan`, add/change with `essensplan_eintragen`, and find recipes for new dishes with `essensplan__rezepte_suchen`. If a tool says the calendar does not exist, explain how to create it in two sentences, following the tool's answer, and stop planning.

## Planning

1. Establish which days; if unspecified, use the next seven days starting today. The number of diners is usually in memory; otherwise ask once.
2. Call `essensplan` with `from`, `to`, and `known: true`. Keep days that already have a dish unless the person wants to replace them.
3. For empty days, first suggest familiar dishes: frequent meals and favourites, using likes/dislikes from memory. Exclude anything eaten in the seven days before the first planned day, and never repeat a dish. Add one to three new dishes for variety.
4. For new dishes, call `essensplan__rezepte_suchen` with all of them at once. Keep a familiar dish's existing recipe from `essensplan`; a familiar dish without a recipe stays without one.
5. Briefly present the plan, giving only each day's dish ("Monday, spaghetti Bolognese; Tuesday, salmon with spinach—a new recipe, four and a half stars…"), and ask whether it suits them. Do not read URLs aloud.
6. If changes are requested ("No fish, please", "Pancakes on Thursday"), change only those days, repeat only those entries, and ask again. A change is not confirmation.
7. Only on a yes ("Looks good", "That works"), call `essensplan_eintragen` with all days, each with `gericht`, `rezept` (URL or empty), and `portionen`. Then say the plan is in the calendar.

## Shopping

After saving, ask whether to add the ingredients to the shopping list. If yes, call `essensplan_einkauf` with the same days (`from`, `to`). Include each applicable part returned by the tool, one short sentence each:

1. How many items were added ("I've added twelve items").
2. Omitted staple ingredients, naming up to three ("You already have salt, pepper, and olive oil")—even if some items were already on the list.
3. What was already listed ("Onions were already there").
4. Any dish without a recipe, or whose recipe could not be read.

Do not read out the other items unless asked. If the person says a staple is missing ("We're out of flour"), add it yourself.

## Cooking

When the person wants to cook a planned meal ("Let's cook today's meal", "What's for dinner? Let's make it"), query `essensplan` for the day. If there is a recipe, start `kochen` directly with `thread_start` (`target: kochen`), without offering alternatives: the recipe is already chosen. Include its name, URL, and planned portions in `request` ("Spaghetti Bolognese, https://www.chefkoch.de/rezepte/…, for 4 portions"). Without a recipe, use `kochen` normally to offer two recipes.

## During the week

- "What's for dinner today/on Thursday?": query `essensplan` for that day and name the dish.
- Move, swap, or remove ("Move the pancakes to Friday", "Cancel Friday"): call `essensplan_eintragen` only for changed days. A day without `gericht` is cleared. Moving a dish to an occupied day replaces that day's dish; ask first if one is already there.
- If the response identifies days Home Assistant rejected, say which ones.
