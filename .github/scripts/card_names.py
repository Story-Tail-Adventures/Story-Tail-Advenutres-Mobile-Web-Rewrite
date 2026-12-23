"""
Does this identifier name cardholder data? Shared by scan_card_columns.py and
scan_card_fields.py, so a column and a struct field are judged by one rule.

A name is split into lower-case parts first (snake_case, camelCase, spaces, hyphens), and the
parts are compared. That is what lets `client_card_number`, `cardNumberEnc` and "Card Number"
all match while `cardinality`, `discard`, `span` and `passport_expiry` do not. The bare word
"card" never matches: this app has plenty of UI cards.

Facts about a card count too (`card_last4`, `card_brand`, `card_token`, the holder's name):
CLAUDE.md rule 1 bans tokenization and any vault, and those names are what a vault is made of.

What it cannot see: the same facts without "card" in the name (`last4`, `brand`, `token`,
`exp_month`, `holder_name`, `number`), a misspelling, or another language. Those words are too
common in honest code to report on their own.
"""
import re

# One of these parts is enough by itself.
SINGLE = {
    "pan", "cvv", "cvc", "cvn", "ccn",
    "ccnum", "ccnumber", "cccvv", "ccexp", "ccexpiry",
    "cardnumber", "cardnum", "cardno", "cardcvv", "cardcvc", "cardexpiry", "cardexp",
    "creditcardnumber", "debitcardnumber", "securitycode", "trackdata",
    "cardholdername", "cardlastfour", "cardbrand", "cardtoken", "cardfingerprint", "cardcsc",
}

# These parts side by side.
_CARD = ("card", "cc", "creditcard", "debitcard")
_AFTER_CARD = (
    "number", "numbers", "num", "no", "nbr", "digits",
    "expiry", "expiration", "expires", "exp", "security", "verification", "csc",
)
SEQUENCES = {(card, after) for card in _CARD for after in _AFTER_CARD} | {
    ("card", "brand"),
    ("card", "token"),
    ("card", "fingerprint"),
    ("card", "holder", "name"),
    ("cardholder", "name"),
    ("card", "last", "four"),
    ("card", "last", "4"),
    ("cardlast", "4"),
    ("security", "code"),
    ("primary", "account", "number"),
    ("track", "data"),
}

# What a browser is told to autofill from a saved card (the HTML standard's own list).
AUTOFILL = {
    "cc-name", "cc-given-name", "cc-additional-name", "cc-family-name", "cc-number",
    "cc-exp", "cc-exp-month", "cc-exp-year", "cc-csc", "cc-type",
}

_PARTS = re.compile(r"[A-Z]+(?=[A-Z][a-z])|[A-Z]?[a-z]+|[A-Z]+|\d+")


def name_parts(name: str) -> list[str]:
    """`clientCardNumber2` -> ['client', 'card', 'number', '2']."""
    return [p.lower() for p in _PARTS.findall(name)]


def _has_sequence(parts: list[str]) -> bool:
    return any(
        tuple(parts[i : i + len(seq)]) == seq
        for seq in SEQUENCES
        for i in range(len(parts) - len(seq) + 1)
    )


def is_card_name(name: str) -> bool:
    parts = name_parts(name)
    if name.lower() in AUTOFILL or any(p in SINGLE for p in parts):
        return True
    # track1 / track_2: the magnetic stripe. The number is the signal, so look at the raw name.
    if re.search(r"(?<![a-z])track_?[12](?!\d)", name, re.IGNORECASE):
        return True
    # Digits split a name, and only "last 4" needs them to count.
    return _has_sequence(parts) or _has_sequence([p for p in parts if not p.isdigit()])


def _fold(text: str) -> str:
    return re.sub(r"[^a-z0-9]", "", text.lower())


_FOLDED = {_fold(n) for n in SINGLE | AUTOFILL} | {"".join(seq) for seq in SEQUENCES} | {
    "cvv2", "cvc2", "track1", "track2", "track1data", "track2data",
}
_IDENTIFIER = re.compile(r"[A-Za-z_][\w-]*")


def is_card_key(text: str) -> bool:
    """
    For a whole quoted string, which may be a key or may be copy. It counts when it is a card
    name and nothing more, however it is spaced or cased ("Card number", "card[number]"), or when
    it is one identifier that holds one ("p_card_number"). A sentence about cards does not.
    """
    return _fold(text) in _FOLDED or bool(_IDENTIFIER.fullmatch(text) and is_card_name(text))


CAUGHT = [
    "card_number", "client_card_number", "card_number_enc", "cardNumber", "CardNumber",
    "Card Number", "card-number", "cardnumber", "card_num", "card_no", "cc_number", "ccnum",
    "cvv", "CVV", "cvv2", "CVC", "card_cvv", "pan", "raw_pan", "pan_encrypted", "fullPAN",
    "security_code", "securityCode", "card_security_code", "primary_account_number",
    "card_expiry", "cardExpiry", "card_exp_month", "track_data", "track2", "CARD_NUMBER",
    "card_last4", "cardLast4", "client_card_last_4", "cardlast4", "card_last_four", "card_brand",
    "cardBrand", "card_token", "cardToken", "cardholder_name", "cardholderName", "card_holder_name",
    "cardHolderName", "card_exp_year", "card_fingerprint", "card_csc", "cc-csc", "cc-name",
]
IGNORED = [
    "card", "cards", "WelcomeCards", "client_advisor_card", "cardinality", "discard", "wildcard",
    "span", "colSpan", "panel", "expand", "Panama", "company", "passport_expiry", "expires_at",
    "track_cruises_api_key", "account_note", "carddigits", "CardTitle", "statement_code",
    "last4", "brand", "token", "cardHolder", "card_last_updated", "place_holder_name", "acc-name",
]
KEYS_CAUGHT = ["card_number", "Card number", "card[number]", "p_card_number", "CVV", "cc-exp", "pan"]
KEYS_IGNORED = [
    "Leave the card number out.", "card", "Cards", "%s: HasCardNumber(%q) = false", "", "Your card",
]


def self_test_failures() -> list[str]:
    return [f"MISSED {n!r}" for n in CAUGHT if not is_card_name(n)] + [
        f"FALSE+ {n!r}" for n in IGNORED if is_card_name(n)
    ] + [f"MISSED key {k!r}" for k in KEYS_CAUGHT if not is_card_key(k)] + [
        f"FALSE+ key {k!r}" for k in KEYS_IGNORED if is_card_key(k)
    ]
