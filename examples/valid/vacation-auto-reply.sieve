require ["vacation"];

# Answer people, not mailing lists or bulk senders.
if not header :contains "Precedence" ["bulk", "list", "junk"] {
    vacation
        :days 7
        :subject "Out of office"
        :addresses ["me@example.com", "me@example.net"]
        text:
I am away until Monday and will reply when I am back.

For urgent matters, write to help@example.com.
..A line that starts with a dot is dot-stuffed.
.
;
}
