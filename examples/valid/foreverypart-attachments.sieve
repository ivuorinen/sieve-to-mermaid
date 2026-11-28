require ["foreverypart", "mime", "fileinto"];

# Look at every MIME part; quarantine the message once an executable shows up.
foreverypart {
    if header :mime :param "filename" :matches "Content-Disposition" ["*.exe", "*.scr", "*.bat"] {
        fileinto "Quarantine";
        break;
    }
}
