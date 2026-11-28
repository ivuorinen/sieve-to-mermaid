require ["fileinto", "imap4flags"];

# Conditions inside conditions: urgent mail is flagged, then split by origin.
if allof (exists "From", not exists "X-Mailer") {
    if header :matches "Subject" "*[URGENT]*" {
        addflag "\\Flagged";
        if address :domain :is "from" ["example.com", "example.net"] {
            fileinto "Urgent/Internal";
        } else {
            fileinto "Urgent/External";
        }
    } elsif header :contains "Subject" "invoice" {
        fileinto "Finance";
    }
}
