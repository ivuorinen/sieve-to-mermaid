# A personal mail filter.
require ["fileinto", "envelope", "vacation", "vnd.dovecot.pipe", "copy", "imap4flags"];

if header :contains "List-Id" "<dev.lists.example.org>" {
    fileinto "Lists/dev";
    stop;
}

if anyof (header :contains "X-Spam-Flag" "YES",
          allof (size :over 500K, not exists "X-Trusted")) {
    fileinto "Junk";
    stop;
} elsif envelope :is "from" ["boss@example.com", "ceo@example.com"] {
    addflag "\\Flagged";
    redirect :copy "phone@example.net";
} elsif header :matches "Subject" "*invoice*" {
    pipe :copy "archive-invoices";
    fileinto "Finance";
} else {
    vacation :days 7 :subject "Out of office" text:
I am away until Monday.
..Lines starting with a dot are dot-stuffed.
.
;
}

if header :is "X-Bounce" "yes" {
    discard;
}
