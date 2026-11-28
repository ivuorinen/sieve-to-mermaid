# Drop messages that the spam filter has flagged.
if header :contains "X-Spam-Flag" "YES" {
    discard;
    stop;
}
