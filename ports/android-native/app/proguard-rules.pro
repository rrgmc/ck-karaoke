# The app's own rules for R8. The libraries bring theirs.

# JNA finds its own classes by name from native code, and its archive brings no rules.
-keep class com.sun.jna.** { *; }
-dontwarn java.awt.**

# JNA looks up each C function by the name of the method.
-keep interface com.rrgmc.ckkaraoke.core.CkCore { *; }
