require "fileinto";

# The block of the if is never closed.
if header :contains "Subject" "report" {
    fileinto "Reports";
