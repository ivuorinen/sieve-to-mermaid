require "fileinto";

fileinto "Archive";
# else may only follow an if or elsif, not fileinto.
else {
    keep;
}
