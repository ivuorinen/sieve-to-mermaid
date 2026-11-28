require ["fileinto"];

# Ten levels of nested conditions, each narrowing the match further.
if exists "From" {
    if exists "To" {
        if exists "Subject" {
            if exists "Date" {
                if exists "Message-Id" {
                    if not exists "X-Spam-Flag" {
                        if size :under 1M {
                            if header :contains "Subject" "report" {
                                if address :domain :is "from" "example.com" {
                                    if header :contains "Subject" "weekly" {
                                        fileinto "Reports/Weekly";
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}
