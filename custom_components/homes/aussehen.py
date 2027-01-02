"""The look „Homes“ for Home Assistant: the colours and shapes of mdopp/gestaltung."""

NAME = "Homes"


def _seite(bg, panel, card, edge, line, ink, muted, accent, accent_ink, soft, ok, warn, bad, aus):
    return {
        "primary-color": accent,
        "accent-color": accent,
        "text-primary-color": accent_ink,
        "primary-text-color": ink,
        "secondary-text-color": muted,
        "disabled-text-color": muted,
        "primary-background-color": bg,
        "secondary-background-color": panel,
        "lovelace-background": bg,
        "card-background-color": card,
        "ha-card-background": card,
        "ha-card-border-color": "transparent",
        "divider-color": line,
        "outline-color": edge,
        "sidebar-background-color": panel,
        "sidebar-text-color": ink,
        "sidebar-icon-color": muted,
        "sidebar-selected-text-color": accent,
        "sidebar-selected-icon-color": accent,
        "app-header-background-color": bg,
        "app-header-text-color": ink,
        "app-header-border-bottom": "1px solid transparent",
        "switch-checked-color": accent,
        "switch-checked-button-color": accent,
        "switch-checked-track-color": accent,
        "state-light-active-color": accent,
        "state-switch-active-color": accent,
        "state-cover-active-color": accent,
        "state-icon-color": muted,
        "state-inactive-color": aus,
        "success-color": ok,
        "warning-color": warn,
        "error-color": bad,
        "input-fill-color": panel,
        "ha-color-fill-primary-quiet-resting": soft,
    }


DUNKEL = _seite("#070709", "#0c0c0e", "#14141a", "rgba(255,255,255,.12)", "rgba(255,255,255,.07)", "#f2f2f5", "#9aa0ae", "#f97316", "#070709", "rgba(249,115,22,.14)", "#10b981", "#f59e0b", "#ef5350", "#6b7280")
HELL = _seite("#f1f5f9", "#ffffff", "#ffffff", "rgba(15,23,42,.14)", "rgba(15,23,42,.08)", "#0f172a", "#5b6474", "#c2410c", "#ffffff", "rgba(194,65,12,.10)", "#047857", "#a14a07", "#b91c1c", "#7c8596")

THEMA = {
    "ha-card-border-radius": "16px",
    "ha-card-box-shadow": "none",
    "ha-font-family-body": 'system-ui,-apple-system,"Segoe UI",Roboto,sans-serif',
    "modes": {"dark": DUNKEL, "light": HELL},
}
