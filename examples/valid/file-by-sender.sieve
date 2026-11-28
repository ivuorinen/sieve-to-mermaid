require ["fileinto"];

# Sort by who sent the message; anything else stays in INBOX.
if address :is "from" "boss@example.com" {
    fileinto "Work/Priority";
} elsif address :domain :is "from" "example.com" {
    fileinto "Work";
} elsif address :localpart :is "from" ["noreply", "no-reply", "donotreply"] {
    fileinto "Automated";
} else {
    keep;
}
