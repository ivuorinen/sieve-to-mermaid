require ["reject", "fileinto"];

# Refuse huge messages with an explanation, then sort the rest by size.
if size :over 25M {
    reject text:
This message is larger than 25 MB and was not delivered.
Please share large files with a link instead.
.
;
    stop;
}

if size :over 5M {
    fileinto "Large";
} elsif size :under 2K {
    fileinto "Tiny";
}
