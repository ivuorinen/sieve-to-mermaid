require "fileinto";

# elsif must follow an if or another elsif.
elsif header :contains "Subject" "report" {
    fileinto "Reports";
}
