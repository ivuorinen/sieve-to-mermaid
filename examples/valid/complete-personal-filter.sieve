# A personal filter that combines most of the common extensions.
require ["fileinto", "mailbox", "envelope", "imap4flags", "variables",
         "relational", "comparator-i;ascii-numeric", "body", "date",
         "enotify", "ereject", "vacation", "copy"];

# 1. Mail loops and blocked senders.
if header :contains "X-Loop" "me@example.com" {
    discard;
    stop;
}
if address :domain :is "from" ["spam.example", "junk.example"] {
    ereject "Mail from your domain is not accepted.";
    stop;
}

# 2. Spam scored by the server.
if header :value "ge" :comparator "i;ascii-numeric" "X-Spam-Score" "10" {
    discard;
    stop;
} elsif header :value "ge" :comparator "i;ascii-numeric" "X-Spam-Score" "5" {
    fileinto :create "Junk";
    stop;
}

# 3. Family gets a notification, work is split by time of day.
if address :matches "from" "*" {
    set "sender" "${1}";
}
if address :is "from" ["mom@example.org", "dad@example.org"] {
    addflag "\\Flagged";
    notify :importance "1" :message "Family: ${sender}" "mailto:me+alerts@example.com";
    keep;
} elsif address :domain :is "from" "work.example.com" {
    if currentdate :value "ge" :comparator "i;ascii-numeric" "hour" "18" {
        fileinto :create "Work/After hours";
    } else {
        fileinto :create "Work";
    }
}

# 4. Newsletters, recognised by their body.
if allof (exists "List-Unsubscribe", body :text :contains "unsubscribe") {
    fileinto :create "Newsletters";
    stop;
}

# 5. An away message for people, and an archive copy of everything left.
if not header :contains "Precedence" ["bulk", "list", "junk"] {
    vacation :days 3 :subject "Away" "I will reply when I am back.";
}
redirect :copy "archive@example.com";
