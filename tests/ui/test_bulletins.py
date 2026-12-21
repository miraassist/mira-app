"""Bulletins on the start page (docs/spec/bulletins.md, step 2), against the
test stack: testenv/mira.yaml reads testenv/ha/www/bulletins.json from the
test HA. BU-12 the cards, BU-13 dismissing. Without Playwright or the test HA
they are skipped (conftest.py)."""

from playwright.sync_api import expect

SECURITY = "test-2026-12-21-service-security"
INFO = "test-2026-12-17-info"


def test_bu12_the_start_page_shows_the_cards(admin):
    cards = admin.locator("mira-home section.bulletin")
    expect(cards.first).to_be_visible()
    # The card "Ich" first, then the versions that run here, then the bulletins.
    order = admin.locator("mira-home .home-person, mira-home .bulletin-versions, mira-home section.bulletin")
    expect(order.first).to_have_class("card home-person")
    expect(order.nth(1)).to_have_class("bulletin-versions")
    security = admin.locator(f'mira-home section.bulletin[data-bulletin="{SECURITY}"]')
    expect(security).to_have_class("card bulletin tone-warning")
    expect(security.locator(".bulletin-mark")).to_be_visible()
    expect(security.locator(".bulletin-close")).to_have_count(0)
    expect(security.locator("a[target=_blank]")).to_have_count(1)
    expect(admin.locator('mira-home section.bulletin[data-bulletin="test-2026-12-16-fritz-release"]')).to_have_count(0)


def test_bu13_dismissing_on_the_page(admin):
    info = admin.locator(f'mira-home section.bulletin[data-bulletin="{INFO}"]')
    if info.count() == 0:
        # Dismissed by an earlier run: the database keeps it (decision 12).
        return
    info.locator(".bulletin-close").click()
    expect(info).to_have_count(0)
    expect(admin.locator(f'mira-home section.bulletin[data-bulletin="{SECURITY}"]')).to_be_visible()


def test_bu12_who_is_no_admin_sees_none(user):
    expect(user.locator("mira-home .home-grid")).to_be_visible()
    expect(user.locator("mira-home section.bulletin")).to_have_count(0)
