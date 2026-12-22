"""
Does this identifier name cardholder data? Shared by scan_card_columns.py and
scan_card_fields.py, so a column and a struct field are judged by one rule.

A name is split into lower-case parts first (snake_case, camelCase, spaces, hyphens), and the
parts are compared. That is what lets `client_card_number`, `cardNumberEnc` and "Card Number"
all match while `cardinality`, `discard`, `span` and `passport_expiry` do not. The bare word
"card" never matches: this app has plenty of UI cards.
"""
import re

# One of these parts is enough by itself.
SINGLE = {
    "pan", "cvv", "cvc", "cvn", "ccn",
    "ccnum", "ccnumber", "cccvv", "ccexp", "ccexpiry",
    "cardnumber", "cardnum", "cardno", "cardcvv", "cardcvc", "cardexpiry", "cardexp",
    "creditcardnumber", "debitcardnumber", "securitycode", "trackdata",
}

# These parts side by side.
_CARD = ("card", "cc", "creditcard", "debitcard")
_AFTER_CARD = (
    "number", "numbers", "num", "no", "nbr", "digits",
    "expiry", "expiration", "expires", "exp", "security", "verification",
)
SEQUENCES = {(card, after) for card in _CARD for after in _AFTER_CARD} | {
    ("security", "code"),
    ("primary", "account", "number"),
    ("track", "data"),
}

_PARTS = re.compile(r"[A-Z]+(?=[A-Z][a-z])|[A-Z]?[a-z]+|[A-Z]+|\d+")


def name_parts(name: str) -> list[str]:
    """`clientCardNumber2` -> ['client', 'card', 'number']. Digits only split, never count."""
    return [p.lower() for p in _PARTS.findall(name) if not p.isdigit()]


def is_card_name(name: str) -> bool:
    parts = name_parts(name)
    if any(p in SINGLE for p in parts):
        return True
    # track1 / track_2: the magnetic stripe. The number is the signal, so look at the raw name.
    if re.search(r"(?<![a-z])track_?[12](?!\d)", name, re.IGNORECASE):
        return True
    return any(
        tuple(parts[i : i + len(seq)]) == seq
        for seq in SEQUENCES
        for i in range(len(parts) - len(seq) + 1)
    )


CAUGHT = [
    "card_number", "client_card_number", "card_number_enc", "cardNumber", "CardNumber",
    "Card Number", "card-number", "cardnumber", "card_num", "card_no", "cc_number", "ccnum",
    "cvv", "CVV", "cvv2", "CVC", "card_cvv", "pan", "raw_pan", "pan_encrypted", "fullPAN",
    "security_code", "securityCode", "card_security_code", "primary_account_number",
    "card_expiry", "cardExpiry", "card_exp_month", "track_data", "track2", "CARD_NUMBER",
]
IGNORED = [
    "card", "cards", "WelcomeCards", "client_advisor_card", "cardinality", "discard", "wildcard",
    "span", "colSpan", "panel", "expand", "Panama", "company", "passport_expiry", "expires_at",
    "track_cruises_api_key", "account_note", "carddigits", "CardTitle", "statement_code",
]


def self_test_failures() -> list[str]:
    return [f"MISSED {n!r}" for n in CAUGHT if not is_card_name(n)] + [
        f"FALSE+ {n!r}" for n in IGNORED if is_card_name(n)
    ]
