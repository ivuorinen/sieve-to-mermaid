if header :contains "Subject" "report" {
    keep;
} else header :contains "Subject" "invoice" {
    discard;
}
