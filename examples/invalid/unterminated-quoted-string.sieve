# The subject string never gets its closing quote.
if header :contains "Subject" "never closed {
    discard;
}
