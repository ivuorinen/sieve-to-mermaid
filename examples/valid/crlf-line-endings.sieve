require ["fileinto", "vacation"];

# Written on Windows: every line ends in CRLF, multi-line strings included.
if header :contains "Subject" "report" {
    fileinto "Reports";
} else {
    vacation :days 1 text:
Thanks, I got your message.
..And this line was dot-stuffed.
.
;
}
