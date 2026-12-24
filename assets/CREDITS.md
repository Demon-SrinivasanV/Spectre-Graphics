# Credits and licences

Spectre Graphics itself is free software under the MIT licence (see `LICENSE`).
It is written from scratch in Go and needs nothing but Go's standard library.

The fonts and part of the art inside it were made by many people over almost
sixty years. This page says who they are and on what terms their work is
included. `spectre credits` prints it, and `spectre info FONT` shows whatever
the makers of a FIGlet or TrueType font wrote into the font itself.

**If something here is yours** and you want it credited in another way, or
taken out, please open an issue in the repository and it will be done.

## What is bundled

| What | How many | Where it comes from | Terms |
|---|---:|---|---|
| FIGlet fonts | 324 | [figlet.js](https://github.com/patorjk/figlet.js), collected by Patrick Gillespie and contributors, many by way of JavE by Markus Gebhard | collection MIT; each font keeps its author's notes |
| FIGlet fonts | 15 | [xero/figlet-fonts](https://github.com/xero/figlet-fonts), [cmatsuoka/figlet-fonts](https://github.com/cmatsuoka/figlet-fonts) | shared by their authors, see below |
| FIGlet fonts of FIGlet itself | among the above | [FIGlet](https://github.com/cmatsuoka/figlet) by Glenn Chappell, Ian Chai, John Cowan, Christiaan Keet and Claudio Matsuoka | BSD, 3 clauses |
| TOIlet fonts | 5, more among the above | [TOIlet](https://github.com/cacalabs/toilet) by Sam Hocevar, with fonts by Mark Schreiber | WTFPL, version 2 |
| Commodore 64 fonts | 182 | converted for FIGlet by David Proper | shared without a licence, see below |
| X11 bitmap fonts | 45 | converted for FIGlet by John Cowan | notices below |
| TheDraw fonts | 3,384 | the bulletin board scene of the 1990s, gathered by [Roy/SAC](https://roysac.com/thedrawfonts-tdf.html) and [tdfiglet](https://github.com/xero/tdfiglet) | shared without a licence, see below |
| Unscii and system fonts | 17 | [Unscii](https://github.com/viznut/unscii) by Viznut | public domain (or CC0) |
| Spleen | 6 | [Spleen](https://github.com/fcambus/spleen) by Frederic Cambus | BSD, 2 clauses |
| GNU Unifont 18.0.02 | 1 | [Unifont](https://unifoundry.com/unifont/) by Roman Czyborra, Paul Hardy and many others | SIL Open Font License 1.1 |
| Hershey pen fonts | 31 | drawn by Dr. A. V. Hershey around 1967 | notice below |
| EMS pen fonts | 9 | [Hershey Text JS](https://github.com/techninja/hersheytextjs), Evil Mad Scientist Laboratories | SIL Open Font License 1.1 |
| TrueType fonts | 38 | [Google Fonts](https://github.com/google/fonts) | SIL Open Font License 1.1 |
| DejaVu Sans Mono 2.37 | 1 | [DejaVu Fonts](https://github.com/dejavu-fonts/dejavu-fonts), based on Bitstream Vera and Arev; SVG pictures carry the letters they need from it | notices below |
| Sprites | 1,648 | [Dungeon Crawl Stone Soup tiles](https://github.com/crawl/tiles), November 2015 | CC0; tiles with unclear ownership were left out |
| System logos | 535 | [fastfetch](https://github.com/fastfetch-cli/fastfetch) by Linus Dierheimer, Carter Li and contributors | MIT |
| Spinners | 90 | [cli-spinners](https://github.com/sindresorhus/cli-spinners) by Sindre Sorhus | MIT |
| 15 drawings | 15 | shipped with Console Graphics v1 | the original artists are not known |
| Classic font, other drawings, computed art, scenes, effects, spinners | the rest | made for this project | MIT |

## Fonts and art without a formal licence

- **TheDraw fonts** were drawn by members of ANSI art groups and traded freely
  between bulletin boards. Hardly any carries a licence. Their names often tell
  the maker or the group.
- **Contributed FIGlet fonts** were sent in to be used and passed on with
  FIGlet. Many say so in their notes ("permission is hereby given to modify
  this font, as long as the modifier's name is placed on a comment line"),
  others say nothing. The notes are kept word for word.
- **Commodore 64 fonts** are character sets from games and demos of the 1980s,
  converted by David Proper.
- **Fifteen drawings of Console Graphics v1** (group "originals") show
  characters and marks such as Pokemon, Quake, Mortal Kombat, Hitman, Lara
  Croft and Space Invaders. They are fan art by unknown ASCII artists, taken
  from community collections such as asciiart.eu and art.py, as the README of
  that version says. If you know who drew one of them, please tell us.

Names, logos and characters belong to their owners. Showing them here does not
mean that they support this project or have anything to do with it.

## Ideas

The scenes and effects are new code, but they stand on the shoulders of
programs everybody should try: donut.c by Andy Sloane, asciiquarium by Kirk
Baucom, cmatrix by Chris Allegretta, sl by Toyoda Masashi, cbonsai by John
Allbritten, pipes.sh, cowsay by Tony Monroe, boxes by Thomas Jensen, lolcat,
TerminalTextEffects by Chris Builds, and the demos of the Amiga and the PC.

# Licence texts

## MIT licence

For the collections and data of:

```text
figlet.js      Copyright (C) 2014-present Patrick Gillespie and other contributors
fastfetch      Copyright (c) 2021-2023 Linus Dierheimer
               Copyright (c) 2022-2026 Carter Li
cli-spinners   Copyright (c) Sindre Sorhus (https://sindresorhus.com)
```

```text
Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## FIGlet: BSD licence, 3 clauses

```text
Copyright (C) 1991, 1993, 1994 Glenn Chappell and Ian Chai
Copyright (C) 1996, 1997, 1998, 1999, 2000, 2001 John Cowan
Copyright (C) 2002 Christiaan Keet
Copyright (C) 2011 Claudio Matsuoka
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions
are met:

1. Redistributions of source code must retain the above copyright
   notice, this list of conditions and the following disclaimer.
2. Redistributions in binary form must reproduce the above copyright
   notice, this list of conditions and the following disclaimer in the
   documentation and/or other materials provided with the distribution.
3. Neither the name of the copyright holders nor the names of their
   contributors may be used to endorse or promote products derived
   from this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS
FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE
COPYRIGHT HOLDERS OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT,
INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING,
BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS
OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND
ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR
TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE
USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

## Spleen: BSD licence, 2 clauses

```text
Copyright (c) 2018-2026, Frederic Cambus
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

  * Redistributions of source code must retain the above copyright
    notice, this list of conditions and the following disclaimer.

  * Redistributions in binary form must reproduce the above copyright
    notice, this list of conditions and the following disclaimer in the
    documentation and/or other materials provided with the distribution.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE
ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS
BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR
CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF
SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS
INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN
CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE)
ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
POSSIBILITY OF SUCH DAMAGE.
```

## TOIlet fonts: WTFPL

```text
Copyright (C) Sam Hocevar <sam@hocevar.net>
Faux Cyrillic and Full Cyrillic by Mark Schreiber

This font is free software. It comes without any warranty, to the extent
permitted by applicable law. You can redistribute it and/or modify it under
the terms of the Do What The Fuck You Want To Public License, Version 2,
as published by Sam Hocevar. See http://sam.zoy.org/wtfpl/COPYING for more
details.
```

## Hershey fonts

```text
USE RESTRICTION:
    This distribution of the Hershey Fonts may be used by anyone for
    any purpose, commercial or otherwise, providing that:
        1. The following acknowledgements must be distributed with
            the font data:
            - The Hershey Fonts were originally created by Dr.
                A. V. Hershey while working at the U. S.
                National Bureau of Standards.
            - The format of the Font data in this distribution
                was originally created by
                    James Hurt
                    Cognition, Inc.
                    900 Technology Park Drive
                    Billerica, MA 01821
                    (mit-eddie!ci-dandelion!hurt)
        2. The font data in this distribution may be converted into
            any other format *EXCEPT* the format distributed by
            the U.S. NTIS (which organization holds the rights
            to the distribution and use of the font data in that
            particular format). Not that anybody would really
            *want* to use their format... each point is described
            in eight bytes as "xxx yyy:", where xxx and yyy are
            the coordinate values as ASCII numbers.
```

The data in the archive is a compact form of the .jhf files, not the NTIS format.

## X11 bitmap fonts

**x11-cour x11-courb x11-courbi x11-couri x11-helv x11-helvb x11-helvbi x11-helvi x11-times x11-xcour x11-xcourb x11-xcourbi x11-xcouri x11-xhelv x11-xhelvb x11-xhelvbi x11-xhelvi x11-xtimes**

```text
Copyright 1984-1989, 1994 Adobe Systems Incorporated.
Copyright 1988, 1994 Digital Equipment Corporation.

Adobe is a trademark of Adobe Systems Incorporated which may be
registered in certain jurisdictions.
Permission to use these trademarks is hereby granted only in
association with the images described in this file.

Permission to use, copy, modify, distribute and sell this software
and its documentation for any purpose and without fee is hereby
granted, provided that the above copyright notices appear in all
copies and that both those copyright notices and this permission
notice appear in supporting documentation, and that the names of
Adobe Systems and Digital Equipment Corporation not be used in
advertising or publicity pertaining to distribution of the software
without specific, written prior permission.  Adobe Systems and
Digital Equipment Corporation make no representations about the
suitability of this software for any purpose.  It is provided "as
is" without express or implied warranty.
```

**x11-clb6x10 x11-clb8x10 x11-clb8x8 x11-cli8x8 x11-clr4x6 x11-clr5x10 x11-clr5x6 x11-clr5x8 x11-clr6x10 x11-clr6x6 x11-clr6x8 x11-clr7x10 x11-clr7x8 x11-clr8x10 x11-clr8x8**

```text
Copyright 1989 Dale Schumacher, dal@syntel.mn.org
399 Beacon Ave.
St. Paul, MN  55104-3527

Permission to use, copy, modify, and distribute this software and
its documentation for any purpose and without fee is hereby
granted, provided that the above copyright notice appear in all
copies and that both that copyright notice and this permission
notice appear in supporting documentation, and that the name of
Dale Schumacher not be used in advertising or publicity pertaining to
distribution of the software without specific, written prior
permission.  Dale Schumacher makes no representations about the
suitability of this software for any purpose.  It is provided "as
is" without express or implied warranty.
```

**x11-chartr x11-chartri x11-xchartr x11-xchartri**

```text
Copyright 1988 Bitstream, Inc., Cambridge, Massachusetts, USA
Bitstream and Charter are registered trademarks of Bitstream, Inc.

The names "Bitstream" and "Charter" are registered trademarks of
Bitstream, Inc.  Permission to use these trademarks is hereby
granted only in association with the images described in this file.

Permission to use, copy, modify, and distribute this software and
its documentation for any purpose and without fee is hereby
granted, provided that the above copyright notice appear in all
copies and that both that copyright notice and this permission
notice appear in supporting documentation, and that the name of
Bitstream not be used in advertising or publicity pertaining to
distribution of the software without specific, written prior
permission.  Bitstream makes no representations about the
suitability of this software for any purpose.  It is provided "as
is" without express or implied warranty.

BITSTREAM DISCLAIMS ALL WARRANTIES WITH REGARD TO THIS SOFTWARE,
INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS, IN
NO EVENT SHALL BITSTREAM BE LIABLE FOR ANY SPECIAL, INDIRECT OR
CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM LOSS
OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT,
NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF OR IN
CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
```

**x11-utopia x11-utopiab x11-utopiabi x11-utopiai**

```text
Copyright (c) 1989, 1991 Adobe Systems Incorporated.  All rights reserved.
Utopia is a registered trademark of Adobe Systems Incorporated.
```

**x11-6x10**

```text
Upper half by gildea April 1994
```

**x11-6x9**

```text
Copyright (c) 1989  X Consortium

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.  IN NO EVENT SHALL THE
X CONSORTIUM BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN
AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

Except as contained in this notice, the name of the X Consortium shall not be
used in advertising or otherwise to promote the sale, use or other dealings
in this Software without prior written authorization from the X Consortium.

Author:  Jim Fulton, MIT X Consortium
```

**x11-5x7**

```text
Copyright (c) 1991  X Consortium

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.  IN NO EVENT SHALL THE
X CONSORTIUM BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN
AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

Except as contained in this notice, the name of the X Consortium shall not be
used in advertising or otherwise to promote the sale, use or other dealings
in this Software without prior written authorization from the X Consortium.

Author:  Stephen Gildea, MIT X Consortium, June 1991
```

**x11-5x8**

```text
Copyright 1989 Cognition Corp.

Permission to use, copy, modify, and distribute this software and its
documentation for any purpose and without fee is hereby granted,
provided that the above copyright notice appear in all copies and that
both that copyright notice and this permission notice appear in
supporting documentation, and that the name of Cognition Corp. not be
used in advertising or publicity pertaining to distribution of the
software without specific, written prior permission.  Cognition Corp.
makes no representations about the suitability of this software for any
purpose.  It is provided "as is" without express or implied warranty.

COGNITION CORP. DISCLAIMS ALL WARRANTIES WITH REGARD TO THIS SOFTWARE,
INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS, IN NO
EVENT SHALL COGNITION CORP.  BE LIABLE FOR ANY SPECIAL, INDIRECT OR
CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM LOSS OF
USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR
OTHER TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR
PERFORMANCE OF THIS SOFTWARE.
```

## DejaVu Sans Mono

```text
Fonts are (c) Bitstream (see below). DejaVu changes are in public domain.
Glyphs imported from Arev fonts are (c) Tavmjong Bah (see below)


Bitstream Vera Fonts Copyright
------------------------------

Copyright (c) 2003 by Bitstream, Inc. All Rights Reserved. Bitstream Vera is
a trademark of Bitstream, Inc.

Permission is hereby granted, free of charge, to any person obtaining a copy
of the fonts accompanying this license ("Fonts") and associated
documentation files (the "Font Software"), to reproduce and distribute the
Font Software, including without limitation the rights to use, copy, merge,
publish, distribute, and/or sell copies of the Font Software, and to permit
persons to whom the Font Software is furnished to do so, subject to the
following conditions:

The above copyright and trademark notices and this permission notice shall
be included in all copies of one or more of the Font Software typefaces.

The Font Software may be modified, altered, or added to, and in particular
the designs of glyphs or characters in the Fonts may be modified and
additional glyphs or characters may be added to the Fonts, only if the fonts
are renamed to names not containing either the words "Bitstream" or the word
"Vera".

This License becomes null and void to the extent applicable to Fonts or Font
Software that has been modified and is distributed under the "Bitstream
Vera" names.

The Font Software may be sold as part of a larger software package but no
copy of one or more of the Font Software typefaces may be sold by itself.

THE FONT SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS
OR IMPLIED, INCLUDING BUT NOT LIMITED TO ANY WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT OF COPYRIGHT, PATENT,
TRADEMARK, OR OTHER RIGHT. IN NO EVENT SHALL BITSTREAM OR THE GNOME
FOUNDATION BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, INCLUDING
ANY GENERAL, SPECIAL, INDIRECT, INCIDENTAL, OR CONSEQUENTIAL DAMAGES,
WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF
THE USE OR INABILITY TO USE THE FONT SOFTWARE OR FROM OTHER DEALINGS IN THE
FONT SOFTWARE.

Except as contained in this notice, the names of Gnome, the Gnome
Foundation, and Bitstream Inc., shall not be used in advertising or
otherwise to promote the sale, use or other dealings in this Font Software
without prior written authorization from the Gnome Foundation or Bitstream
Inc., respectively. For further information, contact: fonts at gnome dot
org.

Arev Fonts Copyright
------------------------------

Copyright (c) 2006 by Tavmjong Bah. All Rights Reserved.

Permission is hereby granted, free of charge, to any person obtaining
a copy of the fonts accompanying this license ("Fonts") and
associated documentation files (the "Font Software"), to reproduce
and distribute the modifications to the Bitstream Vera Font Software,
including without limitation the rights to use, copy, merge, publish,
distribute, and/or sell copies of the Font Software, and to permit
persons to whom the Font Software is furnished to do so, subject to
the following conditions:

The above copyright and trademark notices and this permission notice
shall be included in all copies of one or more of the Font Software
typefaces.

The Font Software may be modified, altered, or added to, and in
particular the designs of glyphs or characters in the Fonts may be
modified and additional glyphs or characters may be added to the
Fonts, only if the fonts are renamed to names not containing either
the words "Tavmjong Bah" or the word "Arev".

This License becomes null and void to the extent applicable to Fonts
or Font Software that has been modified and is distributed under the
"Tavmjong Bah Arev" names.

The Font Software may be sold as part of a larger software package but
no copy of one or more of the Font Software typefaces may be sold by
itself.

THE FONT SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO ANY WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT
OF COPYRIGHT, PATENT, TRADEMARK, OR OTHER RIGHT. IN NO EVENT SHALL
TAVMJONG BAH BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY,
INCLUDING ANY GENERAL, SPECIAL, INDIRECT, INCIDENTAL, OR CONSEQUENTIAL
DAMAGES, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
FROM, OUT OF THE USE OR INABILITY TO USE THE FONT SOFTWARE OR FROM
OTHER DEALINGS IN THE FONT SOFTWARE.

Except as contained in this notice, the name of Tavmjong Bah shall not
be used in advertising or otherwise to promote the sale, use or other
dealings in this Font Software without prior written authorization
from Tavmjong Bah. For further information, contact: tavmjong @ free
. fr.
```

## SIL Open Font License

GNU Unifont:

```text
Copyright (C) 1998-2026 Roman Czyborra, Paul Hardy, Qianqian Fang, Andrew
Miller, Johnnie Weaver, David Corbett, Ælla Chiana Moskopp, Rebecca
Bettencourt, Minseo Lee, Ho-Seok Ee, et al. License: SIL Open Font License
version 1.1 and GPLv2+: GNU GPL version 2 or later
<http://gnu.org/licenses/gpl.html> with the GNU Font Embedding Exception.
```

It is used here under the Open Font License.

EMS pen fonts:

- EMS Allure, made by Sheldon B. Michaels, converted by Windell H. Oskay, derived from Allura by Rob Leuschke, TypeSETit
- EMS Elfin, made by Sheldon B. Michaels, converted by Windell H. Oskay, derived from Mountains of Christmas by Crystal Kluge, Tart Workshop
- EMS Felix, made by Sheldon B. Michaels, converted by Windell H. Oskay, derived from Felipa by Fontstage
- EMS Nixish, made by Sheldon B. Michaels, converted by Windell H. Oskay, derived from Nixie One by Jovanny Lemonad
- EMS Nixish Italic, made by Sheldon B. Michaels, converted by Windell H. Oskay, derived from Nixie One by Jovanny Lemonad
- EMS Osmotron, made by Sheldon B. Michaels, converted by Windell H. Oskay, derived from Orbitron (Regular) by Matt McInerney, the League of Moveable Type
- EMS Readability, made by Sheldon B. Michaels, converted by Windell H. Oskay, derived from Source Sans Pro-Light by Paul D. Hunt, Adobe
- EMS Readability Italic, made by Sheldon B. Michaels, converted by Windell H. Oskay, derived from Source Sans Pro-Light by Paul D. Hunt, Adobe
- EMS Tech, made by Sheldon B. Michaels, converted by Windell H. Oskay, derived from Architects Daughter by Kimberly Geswein, Kimberly Geswein Fonts

TrueType fonts, bundled exactly as published:

- Copyright (c) 2012, Brian J. Bonislawsky DBA Astigmatic (AOETI) (astigma@astigmatic.com), with Reserved Font Names "Audiowide"
- Copyright 2010 The Bangers Project Authors (https://github.com/googlefonts/bangers)
- Copyright 2022 The Black-Ops Project Authors (https://github.com/googlefonts/googlefonts-project-template)
- Copyright 2023 The Bungee Project Authors (https://github.com/djrrb/Bungee)
- Copyright (c) 2011, Typomondo, with Reserved Font Name "Butcherman".
- Copyright (c) 2012, Font Diner (www.fontdiner.com), with Reserved Font Name "Codystar".
- Copyright (c) 2011, Font Diner, Inc (diner@fontdiner.com), with Reserved Font Names "Creepster"
- Copyright (c) 2011, Typomondo, with Reserved Font Name "Eater".
- Copyright (c) 2011 Johan Kallas (johankallas@gmail.com), Copyright (c) 2011 Mihkel Virkus (mihkelvirkus@gmail.com), with Reserved Font Name Ewert.
- Copyright (c) 2011 by Brian J. Bonislawsky DBA Astigmatic (AOETI) (astigma@astigmatic.com), with Reserved Font Names "Fascinate" and "Fascinate Inline"
- Copyright 2012 The Faster Project Authors (https://github.com/etunni/faster), with Reserved Font Name 'Faster'
- Copyright (c) 2011, Joe Prince, Admix Designs (http://www.admixdesigns.com/), with Reserved Font Names "Geostar" and "Geostar Fill".
- Copyright 2023 The Soft Type Project Authors (https://github.com/scfried/soft-type-jacquard)
- Copyright 2023 The Soft Type Project Authors (https://github.com/scfried/soft-type-jacquarda-bastarda)
- Copyright 2023 The Soft Type Project Authors (https://github.com/scfried/soft-type-jersey)
- Copyright 2011 The Londrina Shadow Authors (https://github.com/marcelommp/Londrina-Typeface), with Reserved Font Name "Londrina Shadow"
- Copyright 2018 The Major Mono Project Authors (https://github.com/googlefonts/majormono)
- Copyright (c) 2009, 2010, 2011 Daniel Johnson (il.basso.buffo@gmail.com).
- Copyright (c) 2012 by Open Window (dathanboardman@gmail.com) with Reseved Font Name "Metal Mania"
- Copyright 2023 The Soft Type Project Authors (https://github.com/scfried/soft-type-micro)
- Copyright (c) 2011 by vernon adams (vern@newtypography.co.uk), with Reserved Font Names "Monoton"
- Copyright (c) 2011, Typomondo, with Reserved Font Name "Nosifer".
- Copyright 2018 The Pacifico Project Authors (https://github.com/googlefonts/Pacifico)
- Copyright 2012 The Press Start 2P Project Authors (cody@zone38.net), with Reserved Font Name "Press Start 2P".
- Copyright (c) 2011 by Brian J. Bonislawsky DBA Astigmatic (AOETI) (astigma@astigmatic.com), with Reserved Font Names "Righteous"
- Copyright (c) 2011 by Sorkin Type Co (www.sorkintype.com), with Reserved Font Name "Rye".
- Copyright 2001 The Silkscreen Project Authors (https://github.com/googlefonts/silkscreen)
- Copyright (c) 2009-2011, Alexey Maslov, Jovanny Lemonad (lemonad@jovanny.ru), with Reserved Font Name 'Stalinist'
- Copyright (c) 2010, j. 'mach' wust, with Reserved Font Name UnifrakturCook. Copyright (c) 2009, Peter Wiegel.
- Copyright (c) 2010, j. 'mach' wust, with Reserved Font Name UnifrakturMaguntia. Copyright (c) 2009, Peter Wiegel.
- Copyright (c) 2011 by Sorkin Type Co (www.sorkintype.com), with Reserved Font Names "Vast" and "Vast Shadow".
- Copyright 2011, The VT323 Project Authors (peter.hull@oikoi.com)
- Copyright (c) 6 April 2011, Lars Berggren (lars@punktlars.se), with Reserved Font Name Wallpoet.

```text
This Font Software is licensed under the SIL Open Font License, Version 1.1.
This license is copied below, and is also available with a FAQ at:
http://scripts.sil.org/OFL


-----------------------------------------------------------
SIL OPEN FONT LICENSE Version 1.1 - 26 February 2007
-----------------------------------------------------------

PREAMBLE
The goals of the Open Font License (OFL) are to stimulate worldwide
development of collaborative font projects, to support the font creation
efforts of academic and linguistic communities, and to provide a free and
open framework in which fonts may be shared and improved in partnership
with others.

The OFL allows the licensed fonts to be used, studied, modified and
redistributed freely as long as they are not sold by themselves. The
fonts, including any derivative works, can be bundled, embedded, 
redistributed and/or sold with any software provided that any reserved
names are not used by derivative works. The fonts and derivatives,
however, cannot be released under any other type of license. The
requirement for fonts to remain under this license does not apply
to any document created using the fonts or their derivatives.

DEFINITIONS
"Font Software" refers to the set of files released by the Copyright
Holder(s) under this license and clearly marked as such. This may
include source files, build scripts and documentation.

"Reserved Font Name" refers to any names specified as such after the
copyright statement(s).

"Original Version" refers to the collection of Font Software components as
distributed by the Copyright Holder(s).

"Modified Version" refers to any derivative made by adding to, deleting,
or substituting -- in part or in whole -- any of the components of the
Original Version, by changing formats or by porting the Font Software to a
new environment.

"Author" refers to any designer, engineer, programmer, technical
writer or other person who contributed to the Font Software.

PERMISSION & CONDITIONS
Permission is hereby granted, free of charge, to any person obtaining
a copy of the Font Software, to use, study, copy, merge, embed, modify,
redistribute, and sell modified and unmodified copies of the Font
Software, subject to the following conditions:

1) Neither the Font Software nor any of its individual components,
in Original or Modified Versions, may be sold by itself.

2) Original or Modified Versions of the Font Software may be bundled,
redistributed and/or sold with any software, provided that each copy
contains the above copyright notice and this license. These can be
included either as stand-alone text files, human-readable headers or
in the appropriate machine-readable metadata fields within text or
binary files as long as those fields can be easily viewed by the user.

3) No Modified Version of the Font Software may use the Reserved Font
Name(s) unless explicit written permission is granted by the corresponding
Copyright Holder. This restriction only applies to the primary font name as
presented to the users.

4) The name(s) of the Copyright Holder(s) or the Author(s) of the Font
Software shall not be used to promote, endorse or advertise any
Modified Version, except to acknowledge the contribution(s) of the
Copyright Holder(s) and the Author(s) or with their explicit written
permission.

5) The Font Software, modified or unmodified, in part or in whole,
must be distributed entirely under this license, and must not be
distributed under any other license. The requirement for fonts to
remain under this license does not apply to any document created
using the Font Software.

TERMINATION
This license becomes null and void if any of the above conditions are
not met.

DISCLAIMER
THE FONT SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO ANY WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT
OF COPYRIGHT, PATENT, TRADEMARK, OR OTHER RIGHT. IN NO EVENT SHALL THE
COPYRIGHT HOLDER BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY,
INCLUDING ANY GENERAL, SPECIAL, INDIRECT, INCIDENTAL, OR CONSEQUENTIAL
DAMAGES, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
FROM, OUT OF THE USE OR INABILITY TO USE THE FONT SOFTWARE OR FROM
OTHER DEALINGS IN THE FONT SOFTWARE.
```
