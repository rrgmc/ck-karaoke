# The app's own rules for R8. The libraries bring theirs.
#
# The Go core will be called through JNA, which finds its own classes, the structures and the callbacks by their
# names. The rules that keep them belong here, in the change that adds JNA.
