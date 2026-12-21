# Reusing the advent calendar

The 2026 calendar (doors 12-14…20) is finished and hides itself. To run it again:

1. **`src/rendelesek/advent.json`**: set a new `id` (`advent-2027`), the dates (`show_from`, `show_until`, `draw_close`,
   `prize_until`, every `days[].date`), the gifts and the prize. The rule fields are explained in its `_info`. A new `id`
   starts a new data file (`adventi-2027.json`), so last year's codes and winner don't mix in.
2. **Tests:** `advent_test.go` uses the 2026 dates; move them with the calendar.
3. **Pictures** (`src/weboldal/site/img/advent/`): the board and door drawings can stay. If you change one, give it a new
   file name (images are cached for 30 days). With a different number of doors, move the rectangles in `ADV_LAY`
   (`site/app.js`).
4. **Staff:** practise with the code `PROBA` in the kitchen app, and check every day in the Irányítópult preview
   ("Előnézet a weboldalon").
5. **Before it starts:** place a real test order with a phone number that has a gift, and reject it afterwards (the code
   becomes usable again).
6. Release Rendelések (and the website if a picture or `ADV_LAY` changed).

Rules worth keeping: one door a day per phone number, future gifts stay secret on the server, codes live for 3 days, the
draw needs at least 3 opened doors. Players' names, phones and e-mails are wiped 30 days after `prize_until`
(`privacy.go`); only the counts stay.

What to look at before 2027: the Irányítópult card shows opened doors, redeemed gifts, revenue and the cost of the gifts
per day. Keep the gifts that brought orders, and replace the ones that were opened but not used.
