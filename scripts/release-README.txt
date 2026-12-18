In Caeli is a 2D space colonization simulation game.

Each zip holds one program for one system. Pick amd64 for most PCs
and Intel Macs, arm64 for Apple silicon Macs (M1 or later) and ARM
machines. No installation is needed.

Windows
-------
1. Unzip the downloaded archive.
2. Run in-caeli.exe.

SmartScreen may warn that the game is unsigned. Click "More info",
then "Run anyway".

macOS
-----
1. Unzip the downloaded archive.
2. The binary is unsigned. In Terminal, go to the folder you
   unzipped, then run:

       xattr -d com.apple.quarantine in-caeli
       ./in-caeli

Alternatively, try opening the game once, then go to System Settings
> Privacy & Security and click "Open Anyway".

Linux
-----
1. Unzip the downloaded archive.
2. Run ./in-caeli from a desktop session (X11 or XWayland) with
   OpenGL support.
3. If it is not executable, run: chmod +x in-caeli

Project page
------------
https://github.com/AbuDhabi/in-caeli

In Caeli is released under the MIT license. It bundles DejaVu
fonts, which are licensed under the Bitstream Vera license; see
DejaVu-LICENSE.txt.