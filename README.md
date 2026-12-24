<p align="center"><img src="docs/hero.svg" width="100%" alt="The words SPECTRE GRAPHICS in big letters with colours flowing through them, and a small white ghost floating beside them"></p>

<h1 align="center">👻 Spectre Graphics</h1>

<p align="center">
<b>Big letters, ASCII art and animation for any terminal, in one single file.</b><br>
4,059 fonts · 2,299 pieces of art · 129 moving scenes · 100 text effects · 168 gradients
</p>

<p align="center">
<a href="#install">Install</a> ·
<a href="#first-minute">First minute</a> ·
<a href="#fonts">Fonts</a> ·
<a href="#colour">Colour</a> ·
<a href="#depth-and-decoration">Depth</a> ·
<a href="#looks">Looks</a> ·
<a href="#art">Art</a> ·
<a href="#motion">Motion</a> ·
<a href="#studio">Studio</a> ·
<a href="#save-it">Save it</a> ·
<a href="#manual">Manual</a>
</p>

<p align="center">
<img src="docs/glance-colour.svg" width="32.5%" alt="Boo! with a rainbow streaming through the letters">
<img src="docs/glance-aquarium.svg" width="32.5%" alt="An aquarium with fish, plants and bubbles">
<img src="docs/glance-effect.svg" width="32.5%" alt="Letters decrypting themselves, then glowing like neon">
</p>
<p align="center">
<img src="docs/glance-art.svg" width="32.5%" alt="A grinning pumpkin made of characters">
<img src="docs/glance-donut.svg" width="32.5%" alt="A turning donut made of characters">
<img src="docs/glance-say.svg" width="32.5%" alt="A little ghost with a speech bubble">
</p>

**Nothing on this page is a screenshot.** Every picture is something `spectre` drew and saved itself: real characters
that stay sharp however far you zoom in. The title bar shows the command that made it. Many of them move; if they stand
still, your system is set to reduce motion. A block like the next one is plain text, ready to copy.

<!-- $ spectre -f larry-3d Spectre -->
```text
 ____                           __
/\  _`\                        /\ \__
\ \,\L\_\  _____      __    ___\ \ ,_\  _ __    __
 \/_\__ \ /\ '__`\  /'__`\ /'___\ \ \/ /\`'__\/'__`\
   /\ \L\ \ \ \L\ \/\  __//\ \__/\ \ \_\ \ \//\  __/
   \ `\____\ \ ,__/\ \____\ \____\\ \__\\ \_\\ \____\
    \/_____/\ \ \/  \/____/\/____/ \/__/ \/_/ \/____/
             \ \_\
              \/_/
```

| In the box | |
|:--|:--|
| 🔤 **[4,059 fonts](docs/FONTS.md)** | FIGlet and TOIlet, TheDraw colour fonts of the BBS days, outline, pen and pixel fonts, or your own files. **Any of them in any size.** |
| 🌈 **Colour in every letter** | 168 gradients and 33 ways to run them: across, down, around, per letter, per word, still or streaming |
| 🖼 **[2,299 pieces of art](docs/ART.md)** | Line drawings, pictures computed on the spot, pixel sprites, the logos of 535 systems |
| 🎬 **[Everything moves](docs/MOTION.md)** | 129 scenes, 100 text effects, 141 spinners, a clock, a timer |
| 🎨 **A studio** | Design with live preview, take the finished command with you |
| 💾 **22 formats** | Pictures, films, web pages, scripts, source code for eight languages |
| 📦 **One file** | Nothing to install beside it, nothing to download later, never online. Written in Go without a single dependency |

<p align="center"><img src="docs/title-install.svg" width="100%" alt="Install"></p>

## Install

Spectre is one program file with everything inside. Fetch it, run it, done. To remove it, delete it.

**macOS and Linux**

```sh
repo=https://github.com/Demon-SrinivasanV/Spectre-Graphics
curl -fLo spectre "$repo/releases/latest/download/spectre-$(uname -s)-$(uname -m)"
chmod +x spectre
./spectre Hello
```

To use it from every folder, put it where your shell looks for programs: `sudo mv spectre /usr/local/bin/`

**Windows**, in PowerShell

```powershell
$repo = "https://github.com/Demon-SrinivasanV/Spectre-Graphics"
curl.exe -fLo spectre.exe "$repo/releases/latest/download/spectre-Windows-x86_64.exe"
.\spectre.exe Hello
```

On a computer with an ARM processor, take `spectre-Windows-arm64.exe`. [Windows Terminal](https://aka.ms/terminal)
shows all colours and characters.

**With Go** 1.21 or newer

```sh
go install github.com/Demon-SrinivasanV/Spectre-Graphics/v2/cmd/spectre@latest
```

**From this repository**

```sh
git clone https://github.com/Demon-SrinivasanV/Spectre-Graphics.git
cd Spectre-Graphics
go build -o spectre ./cmd/spectre
./spectre Hello
```

**Anything else:** the [releases page](https://github.com/Demon-SrinivasanV/Spectre-Graphics/releases) has archives
for 41 systems, among them FreeBSD, OpenBSD, NetBSD, Android, Solaris, AIX, Plan 9 and WebAssembly.

<details>
<summary><b>If something is in the way</b></summary>
<br>

- **macOS will not open a copy you downloaded with a browser.** Run `xattr -d com.apple.quarantine spectre` once.
- **Windows warns of an unknown program** when a browser fetched it. Choose *More info*, then *Run anyway*. The commands
  above avoid the warning.
- **Boxes or question marks instead of letters?** Run `spectre doctor`. It shows what your terminal can do and what to
  change. `--ascii` keeps to the characters every terminal has.
- **Strange letters in files that PowerShell wrote?** It reads what programs print in an old encoding. Save with
  `-o hello.txt` instead of `>`, or give it this line first, which mends `|` as well:
  `$OutputEncoding = [Console]::OutputEncoding = [Text.UTF8Encoding]::new()`
- **Tab completion** for bash, zsh and fish. The first two lines belong into `~/.bashrc` and `~/.zshrc`:

  ```sh
  eval "$(spectre completion bash)"
  eval "$(spectre completion zsh)"
  spectre completion fish > ~/.config/fish/completions/spectre.fish
  ```

  For PowerShell, this line belongs into the file that `$PROFILE` names:

  ```powershell
  spectre completion powershell | Out-String | Invoke-Expression
  ```

</details>

<p align="center"><img src="docs/title-start.svg" width="100%" alt="Hello!"></p>

## First minute

```sh
spectre Hello                             # big letters
spectre -f slant -c sunset Hello          # with a font and a gradient
spectre -c rainbow -a Hello               # with colours that stream
spectre -l neon Open                      # in a ready-made look
spectre fx decrypt "Top secret"           # with an effect
spectre play aquarium                     # a moving scene
spectre art dragon                        # a drawing
spectre say --who owl "Good night"        # a drawing that talks
spectre random                            # a surprise
spectre demo                              # a guided tour
spectre                                   # the studio
```

Any key ends what moves. To find everything else, `spectre help` lists the commands, `spectre help fx` explains one of
them, and `spectre help options` shows every option. If you mistype a name, Spectre suggests the right one.

<p align="center"><img src="docs/title-fonts.svg" width="100%" alt="Fonts, every letter in another font"></p>

## Fonts

```sh
spectre -f slant Hello                    # the first letters of a name are enough
spectre fonts                             # how to find one
spectre fonts gothic --text Dracula       # everything gothic, with your own words
spectre fonts tag:pick                    # the favourites
spectre info slant                        # all characters of a font, and who made it
spectre -f big,doom,slant Ransom          # another font for every letter
```

**➜ [See all 4,059 fonts](docs/FONTS.md)**

### FIGlet and TOIlet

The classics of the terminal since 1991: 572 fonts drawn with characters.

<p align="center"><img src="docs/fonts-figlet.svg" width="100%" alt="Eighteen FIGlet fonts, among them Slant, Doom, Larry 3D, Isometric, Star Wars and Graffiti"></p>

Newer ones use blocks and lines instead of letters and slashes.

<p align="center"><img src="docs/fonts-blocks.svg" width="100%" alt="Eleven fonts made of blocks and lines, among them ANSI Shadow, Delta Corps Priest, Bloody and Pagga"></p>

#### And 87 of them as plain text, by style

<details open>
<summary><b>Straight</b></summary>

<!-- fonts Boo: standard big doom ogre chunky nancyj roman georgia11 rectangles stop small-caps rounded soft kban modular cricket shimrod tinker-toy -->
```text
                             ____                    ______
    ____                    |  _ \                   | ___ \                     ___
   | __ )  ___   ___        | |_) | ___   ___        | |_/ / ___   ___          / __\ ___   ___
   |  _ \ / _ \ / _ \       |  _ < / _ \ / _ \       | ___ \/ _ \ / _ \        /__\/// _ \ / _ \
   | |_) | (_) | (_) |      | |_) | (_) | (_) |      | |_/ / (_) | (_) |      / \/  \ (_) | (_) |
   |____/ \___/ \___/       |____/ \___/ \___/       \____/ \___/ \___/       \_____/\___/ \___/
        standard                    big                     doom                     ogre

                                                                oooooooooo.
                               888888ba                         `888'   `Y8b
    ______                     88    `8b                         888     888  .ooooo.   .ooooo.
   |   __ \.-----.-----.      a88aaaa8P' .d8888b. .d8888b.       888oooo888' d88' `88b d88' `88b
   |   __ <|  _  |  _  |       88   `8b. 88'  `88 88'  `88       888    `88b 888   888 888   888
   |______/|_____|_____|       88    .88 88.  .88 88.  .88       888    .88P 888   888 888   888
                               88888888P `88888P' `88888P'      o888bood8P'  `Y8bod8P' `Y8bod8P'
          chunky                         nancyj                              roman

 `7MM"""Yp,
   MM    Yb                                            ______
   MM    dP  ,pW"Wq.   ,pW"Wq.      _____             (____  \                  ___   ____   ____
   MM"""bg. 6W'   `Wb 6W'   `Wb    | __  |___ ___      ____)  ) ___   ___      \  _) / __ \ / __ \
   MM    `Y 8M     M8 8M     M8    | __ -| . | . |    |  __  ( / _ \ / _ \     |  (  ))__(( ))__((
   MM    ,9 YA.   ,A9 YA.   ,A9    |_____|___|___|    | |__)  ) |_| | |_| |    /__o) \____/ \____/
 .JMMmmmd9   `Ybmd9'   `Ybmd9'                        |______/ \___/ \___/
           georgia11                 rectangles               stop                 small-caps

      ______
     (____  \                       ,-----.                          '||''|.
      ____)  ) ___   ___            |  |) /_  ,---.  ,---.            ||   ||    ...     ...
     |  __  ( / _ \ / _ \           |  .-.  \| .-. || .-. |           ||'''|.  .|  '|. .|  '|.
     | |__)  ) |_| | |_| |          |  '--' /' '-' '' '-' '           ||    || ||   || ||   ||
     |______/ \___/ \___/           `------'  `---'  `---'           .||...|'   '|..|'  '|..|'
            rounded                          soft                              kban

    _______  _______  _______         _______
   |  _    ||       ||       |       |   _   .-----.-----.      ,-.                o--o
   | |_|   ||   _   ||   _   |       |.  1   |  _  |  _  |      |  )               |   |
   |       ||  | |  ||  | |  |       |.  _   |_____|_____|      |-<  ,-. ,-.       O--o  o-o o-o
   |  _   | |  |_|  ||  |_|  |       |:  1    \                 |  ) | | | |       |   | | | | |
   | |_|   ||       ||       |       |::.. .  /                 `-'  `-' `-'       o--o  o-o o-o
   |_______||_______||_______|       `-------'
             modular                        cricket               shimrod           tinker-toy
```

</details>

<details open>
<summary><b>Slanted</b></summary>

<!-- fonts Boo: slant small-slant speed lean italic s-blood rowan-cap pepper peaks-slant invita -->
```text
     ____                                   ________                    _/_/_/
    / __ )____  ____       ___              ___  __ )___________       _/    _/    _/_/      _/_/
   / __  / __ \/ __ \     / _ )___  ___     __  __  |  __ \  __ \     _/_/_/    _/    _/  _/    _/
  / /_/ / /_/ / /_/ /    / _  / _ \/ _ \    _  /_/ // /_/ / /_/ /    _/    _/  _/    _/  _/    _/
 /_____/\____/\____/    /____/\___/\___/    /_____/ \____/\____/    _/_/_/      _/_/      _/_/
        slant             small-slant               speed                        lean

                    @@@@@@@   @@@@@@   @@@@@@            dMMMMb  .aMMMb  .aMMMb
     __             @@!  @@@ @@!  @@@ @@!  @@@          dMP"dMP dMP"dMP dMP"dMP          _
    / _)            @!@!@!@  @!@  !@! @!@  !@!         dMMMMK" dMP dMP dMP dMP          /_)_  _
   /(_)()()         !!:  !!! !!:  !!! !!:  !!!        dMP.aMF dMP.aMP dMP.aMP          /_)/_//_/
                    :: : ::   : :. :   : :. :        dMMMMP"  VMMMP"  VMMMP"
    italic                   s-blood                         rowan-cap                  pepper

               _/\/\/\/\/\___________________________
              _/\/\____/\/\____/\/\/\______/\/\/\___                        ______
             _/\/\/\/\/\____/\/\__/\/\__/\/\__/\/\_                        (, /    )
            _/\/\____/\/\__/\/\__/\/\__/\/\__/\/\_                           /---(  ______
           _/\/\/\/\/\______/\/\/\______/\/\/\___                         ) / ____)(_)(_)
          ______________________________________                         (_/ (
                          peaks-slant                                         invita
```

</details>

<details open>
<summary><b>With depth</b></summary>

<!-- fonts Boo: larry-3d isometric1 isometric3 3-d 3d-diagonal henry-3d sub-zero impossible patorjks-cheese -->
```text
                                                        ___           ___           ___
                                                       /\  \         /\  \         /\  \
        ____                                          /::\  \       /::\  \       /::\  \
       /\  _`\                                       /:/\:\  \     /:/\:\  \     /:/\:\  \
       \ \ \L\ \    ___     ___                     /::\~\:\__\   /:/  \:\  \   /:/  \:\  \
        \ \  _ <'  / __`\  / __`\                  /:/\:\ \:|__| /:/__/ \:\__\ /:/__/ \:\__\
         \ \ \L\ \/\ \L\ \/\ \L\ \                 \:\~\:\/:/  / \:\  \ /:/  / \:\  \ /:/  /
          \ \____/\ \____/\ \____/                  \:\ \::/  /   \:\  /:/  /   \:\  /:/  /
           \/___/  \/___/  \/___/                    \:\/:/  /     \:\/:/  /     \:\/:/  /
                                                      \::/__/       \::/  /       \::/  /
                                                       ~~            \/__/         \/__/
                larry-3d                                          isometric1

                           ___           ___
            _____         /  /\         /  /\
           /  /::\       /  /::\       /  /::\                    ******
          /  /:/\:\     /  /:/\:\     /  /:/\:\                  /*////**
         /  /:/~/::\   /  /:/  \:\   /  /:/  \:\                 /*   /**   ******   ******
        /__/:/ /:/\:| /__/:/ \__\:\ /__/:/ \__\:\                /******   **////** **////**
        \  \:\/:/~/:/ \  \:\ /  /:/ \  \:\ /  /:/                /*//// **/**   /**/**   /**
         \  \::/ /:/   \  \:\  /:/   \  \:\  /:/                 /*    /**/**   /**/**   /**
          \  \:\/:/     \  \:\/:/     \  \:\/:/                  /******* //****** //******
           \  \::/       \  \::/       \  \::/                   ///////   //////   //////
            \__\/         \__\/         \__\/
                       isometric3                                            3-d

     ,---,.
   ,'  .'  \
 ,---.' .' |   ,---.     ,---.
 |   |  |: |  '   ,'\   '   ,'\       ___
 :   :  :  / /   /   | /   /   |     F _ ",   ____      ____       ______     ______     ______
 :   |    ; .   ; ,. :.   ; ,. :    J `-'(|  F __ J    F __ J     /\  == \   /\  __ \   /\  __ \
 |   :     \'   | |: :'   | |: :    | ,--.\ | |--| |  | |--| |    \ \  __<   \ \ \/\ \  \ \ \/\ \
 |   |   . |'   | .; :'   | .; :    F L__J \F L__J J  F L__J J     \ \_____\  \ \_____\  \ \_____\
 '   :  '; ||   :    ||   :    |   J_______J\______/FJ\______/F     \/_____/   \/_____/   \/_____/
 |   |  | ;  \   \  /  \   \  /    |_______FJ______F  J______F
 |   :   /    `----'    `----'
 |   | ,'
 `----'
           3d-diagonal                       henry-3d                         sub-zero

                                                         _____          _____            _____
           _               _            _           ___|\     \    ____|\    \      ____|\    \
          / /\            /\ \         /\ \        |    |\     \  /     /\    \    /     /\    \
         / /  \          /  \ \       /  \ \       |    | |     |/     /  \    \  /     /  \    \
        / / /\ \        / /\ \ \     / /\ \ \      |    | /_ _ /|     |    |    ||     |    |    |
       / / /\ \ \      / / /\ \ \   / / /\ \ \     |    |\    \ |     |    |    ||     |    |    |
      / / /\ \_\ \    / / /  \ \_\ / / /  \ \_\    |    | |    ||\     \  /    /||\     \  /    /|
     / / /\ \ \___\  / / /   / / // / /   / / /    |____|/____/|| \_____\/____/ || \_____\/____/ |
    / / /  \ \ \__/ / / /   / / // / /   / / /     |    /     || \ |    ||    | / \ |    ||    | /
   / / /____\_\ \  / / /___/ / // / /___/ / /      |____|_____|/  \|____||____|/   \|____||____|/
  / / /__________\/ / /____\/ // / /____\/ /         \(    )/        \(    )/         \(    )/
  \/_____________/\/_________/ \/_________/           '    '          '    '           '    '
                   impossible                                      patorjks-cheese
```

</details>

<details open>
<summary><b>Heavy</b></summary>

<!-- fonts Boo: colossal univers basic poison big-money-ne banner3-d alligator crawford cosmic merlin1 star-strips doh -->
```text
  888888b.                       88888888ba
  888  "88b                      88      "8b                            d8888b.  .d88b.   .d88b.
  888  .88P                      88      ,8P                            88  `8D .8P  Y8. .8P  Y8.
  8888888K.  .d88b.  .d88b.      88aaaaaa8P'  ,adPPYba,   ,adPPYba,     88oooY' 88    88 88    88
  888  "Y88bd88""88bd88""88b     88""""""8b, a8"     "8a a8"     "8a    88~~~b. 88    88 88    88
  888    888888  888888  888     88      `8b 8b       d8 8b       d8    88   8D `8b  d8' `8b  d8'
  888   d88PY88..88PY88..88P     88      a8P "8a,   ,a8" "8a,   ,a8"    Y8888P'  `Y88P'   `Y88P'
  8888888P"  "Y88P"  "Y88P"      88888888P"   `"YbbdP"'   `"YbbdP"'
           colossal                            univers                            basic

 @@@@@@@    @@@@@@    @@@@@@
 @@@@@@@@  @@@@@@@@  @@@@@@@@    /$$$$$$$                        '########:::'#######:::'#######::
 @@!  @@@  @@!  @@@  @@!  @@@   | $$__  $$                        ##.... ##:'##.... ##:'##.... ##:
 !@   @!@  !@!  @!@  !@!  @!@   | $$  \ $$  /$$$$$$   /$$$$$$     ##:::: ##: ##:::: ##: ##:::: ##:
 @!@!@!@   @!@  !@!  @!@  !@!   | $$$$$$$  /$$__  $$ /$$__  $$    ########:: ##:::: ##: ##:::: ##:
 !!!@!!!!  !@!  !!!  !@!  !!!   | $$__  $$| $$  \ $$| $$  \ $$    ##.... ##: ##:::: ##: ##:::: ##:
 !!:  !!!  !!:  !!!  !!:  !!!   | $$  \ $$| $$  | $$| $$  | $$    ##:::: ##: ##:::: ##: ##:::: ##:
 :!:  !:!  :!:  !:!  :!:  !:!   | $$$$$$$/|  $$$$$$/|  $$$$$$/    ########::. #######::. #######::
  :: ::::  ::::: ::  ::::: ::   |_______/  \______/  \______/    ........::::.......::::.......:::
 :: : ::    : :  :    : :  :
            poison                       big-money-ne                        banner3-d

       :::::::::  ::::::::  ::::::::     ____    ___    ___
      :+:    :+::+:    :+::+:    :+:    |    \  /   \  /   \    :::::::.      ...         ...
     +:+    +:++:+    +:++:+    +:+     |  o  )Y     YY     Y    ;;;'';;'  .;;;;;;;.   .;;;;;;;.
    +#++:++#+ +#+    +:++#+    +:+      |     T|  O  ||  O  |    [[[__[[\.,[[     \[[,,[[     \[[,
   +#+    +#++#+    +#++#+    +#+       |  O  ||     ||     |    $$""""Y$$$$$,     $$$$$$,     $$$
  #+#    #+##+#    #+##+#    #+#        |     |l     !l     !   _88o,,od8P"888,_ _,88P"888,_ _,88P
 #########  ########  ########          l_____j \___/  \___/    ""YUMMMP"   "YMMMMMP"   "YMMMMMP"
              alligator                       crawford                        cosmic

                                                       -----------    --------     --------
        _______     ______      ______                 ***********   **********   **********
       |   _  "\   /    " \    /    " \                ----       - ----    ---- ----    ----
       (. |_)  :) // ____  \  // ____  \               ***********  ***      *** ***      ***
       |:     \/ /  /    ) :)/  /    ) :)              -----------  ---      --- ---      ---
       (|  _  \\(: (____/ //(: (____/ //               ****       * ****    **** ****    ****
       |: |_)  :)\        /  \        /                -----------   ----------   ----------
       (_______/  \"_____/    \"_____/                 ***********    ********     ********
                    merlin1                                         star-strips

                       BBBBBBBBBBBBBBBBB
                       B::::::::::::::::B
                       B::::::BBBBBB:::::B
                       BB:::::B     B:::::B
                         B::::B     B:::::B   ooooooooooo      ooooooooooo
                         B::::B     B:::::B oo:::::::::::oo  oo:::::::::::oo
                         B::::BBBBBB:::::B o:::::::::::::::oo:::::::::::::::o
                         B:::::::::::::BB  o:::::ooooo:::::oo:::::ooooo:::::o
                         B::::BBBBBB:::::B o::::o     o::::oo::::o     o::::o
                         B::::B     B:::::Bo::::o     o::::oo::::o     o::::o
                         B::::B     B:::::Bo::::o     o::::oo::::o     o::::o
                         B::::B     B:::::Bo::::o     o::::oo::::o     o::::o
                       BB:::::BBBBBB::::::Bo:::::ooooo:::::oo:::::ooooo:::::o
                       B:::::::::::::::::B o:::::::::::::::oo:::::::::::::::o
                       B::::::::::::::::B   oo:::::::::::oo  oo:::::::::::oo
                       BBBBBBBBBBBBBBBBB      ooooooooooo      ooooooooooo
                                                doh
```

</details>

<details open>
<summary><b>Small</b></summary>

<!-- fonts Boo: small mini three-point short bulbhead thin contessa two-point cybersmall straight tombstone wavy broadway-kb double -->
```text
   ___                                                      ____  _____  _____     ,---.
  | _ ) ___  ___      _            |~) _  _      |)        (  _ \(  _  )(  _  )    |---.,---.,---.
  | _ \/ _ \/ _ \    |_) _  _      |_)(_)(_)     |)()()     ) _ < )(_)(  )(_)(     |   ||   ||   |
  |___/\___/\___/    |_)(_)(_)                             (____/(_____)(_____)    `---'`---'`---'
       small           mini       three-point    short           bulbhead               thin

                                                                    __,  _,  _,
  .__             |~) _  _       ___  ____ ____      __             |_) / \ / \       __
  [__) _  _       |_)(_)(_)      |==] [__] [__]     |__) _  _       |_) \ / \ /       )_)  _   _
  [__)(_)(_)                                        |__)(_)(_)      ~    ~   ~       /__) (_) (_)
   contessa       two-point       cybersmall         straight       tombstone            wavy

                                                                   ____ ___   ___
                 ___   ___   ___                                   || ))/ \\ // \\
                | |_) / / \ / / \                                  ||=|(   )|(   ))
                |_|_) \_\_/ \_\_/                                  ||_))\_// \\_//
                   broadway-kb                                          double
```

</details>

<details open>
<summary><b>Written by hand</b></summary>

<!-- fonts Boo: script cursive santa-clara nv-script caligraphy fraktur -->
```text
                                                          ,ggggggggggg,
                                                         dP"""88""""""Y8,
                                                         Yb,  88      `8b
   , __                   __              _ __            `"  88      ,8P
  /|/  \                 /  )            ( /  )               88aaaad8P"
   | __/ __   __        /--<  __ __       /--< __ __          88""""Y8ba    ,ggggg,    ,ggggg,
   |   \/  \_/  \_     /___/_(_)(_)      /___/(_)(_)          88      `8b  dP"  "Y8gggdP"  "Y8ggg
   |(__/\__/ \__/                                             88      ,8P i8'    ,8I i8'    ,8I
                                                              88_____,d8',d8,   ,d8',d8,   ,d8'
                                                             88888888P"  P"Y8888P"  P"Y8888P"
       script            cursive         santa-clara                    nv-script

         ***** **
      ******  ***
     **   *  * **
    *    *  *  **                                       ...     ..
        *  *   *       ****       ****               .=*8888x <"?88h.
       ** **  *       * ***  *   * ***  *           X>  '8888H> '8888          u.          u.
       ** ** *       *   ****   *   ****           '88h. `8888   8888    ...ue888b   ...ue888b
       ** ***       **    **   **    **            '8888 '8888    "88>   888R Y888r  888R Y888r
       ** ** ***    **    **   **    **             `888 '8888.xH888x.   888R I888>  888R I888>
       ** **   ***  **    **   **    **               X" :88*~  `*8888>  888R I888>  888R I888>
       *  **     ** **    **   **    **             ~"   !"`      "888>  888R I888>  888R I888>
          *      ** **    **   **    **              .H8888h.      ?88  u8888cJ888  u8888cJ888
      ****     ***   ******     ******              :"^"88888h.    '!    "*888*P"    "*888*P"
     *  ********      ****       ****               ^    "88888hx.+"       'Y"         'Y"
    *     ****                                             ^"**""
    *
     **
                 caligraphy                                          fraktur
```

</details>

<details open>
<summary><b>Odd</b></summary>

<!-- fonts Boo: graffiti swamp-land ghost bubble puffy fuzzy varsity stampatello weird flower-power fun-faces dancing-font keyboard def-leppard ghoulish diamond jazmine broadway -->
```text
                                                              .-. .-')
                              _______   ______   ______       \  ( OO )
 __________                 /_______/\ /_____/\ /_____/\       ;-----.\  .-'),-----.  .-'),-----.
 \______   \ ____   ____    \::: _  \ \\:::_ \ \\:::_ \ \      | .-.  | ( OO'  .-.  '( OO'  .-.  '
  |    |  _//  _ \ /  _ \    \::(_)  \/_\:\ \ \ \\:\ \ \ \     | '-' /_)/   |  | |  |/   |  | |  |
  |    |   (  <_> |  <_> )    \::  _  \ \\:\ \ \ \\:\ \ \ \    | .-. `. \_) |  |\|  |\_) |  |\|  |
  |______  /\____/ \____/      \::(_)  \ \\:\_\ \ \\:\_\ \ \   | |  \  |  \ |  | |  |  \ |  | |  |
         \/                     \_______\/ \_____\/ \_____\/   | '--'  /   `'  '-'  '   `'  '-'  '
                                                               `------'      `-----'      `-----'
         graffiti                      swamp-land                            ghost

                      ___                                               ______
    _   _   _        (  _`\                    .---.                   |_   _ \
   / \ / \ / \       | (_) )   _      _        : .; :                    | |_) |   .--.    .--.
  ( B | o | o )      |  _ <' /'_`\  /'_`\      :   .' .--.  .--.         |  __'. / .'`\ \/ .'`\ \
   \_/ \_/ \_/       | (_) )( (_) )( (_) )     : .; :' .; :' .; :       _| |__) || \__. || \__. |
                     (____/'`\___/'`\___/'     :___.'`.__.'`.__.'      |_______/  '.__.'  '.__.'
     bubble                  puffy                   fuzzy                      varsity

                                                       _______       ,-----.        ,-----.
                                                      \  ____  \   .'  .-,  '.    .'  .-,  '.
                               __                     | |    \ |  / ,-.|  \ _ \  / ,-.|  \ _ \
    ,-,---.                  |/  |                    | |____/ / ;  \  '_ /  | :;  \  '_ /  | :
     '|___/ ,-. ,-.          |___| ___  ___           |   _ _ '. |  _`,/ \ _/  ||  _`,/ \ _/  |
     ,|   \ | | | |          |   )|   )|   )          |  ( ' )  \: (  '\_/ \   ;: (  '\_/ \   ;
    `-^---' `-' `-'          |__/ |__/ |__/           | (_{;}_) | \ `"/  \  ) /  \ `"/  \  ) /
                                                      |  (_,_)  /  '. \_/``".'    '. \_/``".'
                                                      /_______.'     '-----'        '-----'
      stampatello                 weird                             flower-power

   ___      .-.        .-.             ____     U  ___ u   U  ___ u      _______ _______ _______
  (___)__ c(O_O)c    c(O_O)c        U | __")u    \/"_ \/    \/"_ \/     |\     /|\     /|\     /|
  (O)(O) ,'.---.`,  ,'.---.`,        \|  _ \/    | | | |    | | | |     | +---+ | +---+ | +---+ |
  /  _\ / /|_|_|\ \/ /|_|_|\ \        | |_) |.-,_| |_| |.-,_| |_| |     | |   | | |   | | |   | |
  | |_))| \_____/ || \_____/ |        |____/  \_)-\___/  \_)-\___/      | |B  | | |o  | | |o  | |
  | |_))'. `---' .`'. `---' .`       _|| \\_       \\         \\        | +---+ | +---+ | +---+ |
  (.'-'   `-...-'    `-...-'        (__) (__)     (__)       (__)       |/_____\|/_____\|/_____\|
           fun-faces                         dancing-font                       keyboard

                :           :
               t#,         t#,
  .           ;##W.       ;##W.
  Ef.        :#L:WE      :#L:WE                                     /\\ /\\
  E#Wi      .KG  ,#D    .KG  ,#D        /(,-.     .-./(     .-./(   /\    /\\
  E#K#D:    EE    ;#f   EE    ;#f     ,' _   )  ,'     )  ,'     )  /\     /\\   /\\       /\\
  E#t,E#f. f#.     t#i f#.     t#i   (  '-' (  (  .-, (  (  .-, (   /\\\ /\    /\\  /\\  /\\  /\\
  E#WEE##Wt:#G     GK  :#G     GK     )  _   )  ) '._\ )  ) '._\ )  /\     /\\/\\    /\\/\\    /\\
  E##Ei;;;;.;#L   LW.   ;#L   LW.    (  '-' /  (  ,   (  (  ,   (   /\      /\ /\\  /\\  /\\  /\\
  E#DWWt     t#f f#:     t#f f#:      )/._.'    )/ ._.'   )/ ._.'   /\\\\ /\\    /\\       /\\
  E#t f#K;    f#D#;       f#D#;
  E#Dfff##E,   G#t         G#t
  jLLLLLLLLL;   t           t
            def-leppard                        ghoulish                        diamond

                                         8 888888888o       ,o888888o.         ,o888888o.
       .oPYo.                            8 8888    `88.  . 8888     `88.    . 8888     `88.
       8   `8                            8 8888     `88 ,8 8888       `8b  ,8 8888       `8b
      o8YooP' .oPYo. .oPYo.              8 8888     ,88 88 8888        `8b 88 8888        `8b
       8   `b 8    8 8    8              8 8888.   ,88' 88 8888         88 88 8888         88
       8    8 8    8 8    8              8 8888888888   88 8888         88 88 8888         88
       8oooP' `YooP' `YooP'              8 8888    `88. 88 8888        ,8P 88 8888        ,8P
      :......::.....::.....:             8 8888      88 `8 8888       ,8P  `8 8888       ,8P
      ::::::::::::::::::::::             8 8888    ,88'  ` 8888     ,88'    ` 8888     ,88'
      ::::::::::::::::::::::             8 888888888P       `8888888P'         `8888888P'
             jazmine                                           broadway
```

</details>

### TheDraw

3,384 fonts from the bulletin boards of the 1990s, most of them coloured by hand, one character at a time.

<p align="center"><img src="docs/fonts-thedraw.svg" width="100%" alt="Fifteen coloured letterings in the style of 1990s ANSI art"></p>

### Outline fonts

TrueType fonts become terminal fonts. They are drawn anew for every size, so they never look stretched.

<p align="center"><img src="docs/fonts-outline.svg" width="100%" alt="Pacifico, a black letter, Monoton, Rye, Creepster, Press Start and more"></p>

### Pen fonts, pixel fonts, sizes and ways to draw

<p align="center">
<img src="docs/fonts-stroke.svg" width="49%" alt="Script, Gothic, Allure and Italic letters written with a single line">
<img src="docs/fonts-modes.svg" width="49%" alt="The same word drawn with half blocks, quarter blocks, eighths, braille dots, ASCII, outlines and shades">
</p>
<p align="center">
<img src="docs/fonts-pixel.svg" width="49%" alt="The letters of the IBM PC, Commodore 64, Amiga, ZX Spectrum and Atari">
<img src="docs/fonts-sizes.svg" width="49%" alt="The font Doom at half size, normal, one and a half times and twice the size">
</p>

**Every font can be resized**, the ones made of characters too:

```sh
spectre -s 2 Hello                        # twice as large; also 1.5, 75% or tiny … giant
spectre -s fit Hello                      # as wide as the window
spectre -f pacifico --rows 14 Hello       # an exact height
spectre -f pacifico --mode braille Hello  # another way to draw: octant, ascii, contour …
```

Capitals and small letters stay as you type them. `--case upper`, `lower`, `title`, `swap` or `alternate` changes them,
and if a font lacks a letter in one case, the other one steps in. `--gap`, `--align`, `--vertical`, `--weight` and
`--slant` set the letters closer, wider, below each other, bolder or leaning.

**Your own fonts** work as well. TrueType, OpenType, FIGlet, TOIlet, TheDraw, BDF, PSF, HEX, Hershey and SVG files:

```sh
spectre -f ./MyFont.ttf Hello
spectre convert pacifico pacifico.flf --rows 8    # any font as a FIGlet font, at any size
```

<p align="center"><img src="docs/title-colour.svg" width="100%" alt="Colour, with a rainbow moving through it"></p>

## Colour

<p align="center">
<img src="docs/colour-across.svg" width="32.5%" alt="A rainbow running across the letters">
<img src="docs/colour-down.svg" width="32.5%" alt="Fire running down through the letters">
<img src="docs/colour-diagonal.svg" width="32.5%" alt="Ocean colours running diagonally">
</p>
<p align="center">
<img src="docs/colour-letter.svg" width="32.5%" alt="Every letter in a neon colour of its own">
<img src="docs/colour-plasma.svg" width="32.5%" alt="Lava colours moving like plasma">
<img src="docs/colour-radial.svg" width="32.5%" alt="Candy colours spreading from the middle">
</p>
<p align="center">
<img src="docs/colour-per.svg" width="32.5%" alt="Every letter carries the whole gradient from top to bottom">
<img src="docs/colour-words.svg" width="32.5%" alt="A red B and two golden Os">
<img src="docs/colour-back.svg" width="32.5%" alt="Black letters on a moving sunset">
</p>

| You want | Write |
|:--|:--|
| a gradient | `-c sunset`, turned round with `-c sunset:reverse` |
| your own blend | `-c red,gold,#08f`, or `-c red,white,blue:hard` for stripes |
| streaks down, across, slanted, around | `-m vertical`, `horizontal`, `diagonal`, `radial` … |
| a colour for each letter | `-m letter`, or by name: `--chars "a=red,XY=gold"` |
| the whole gradient in each letter, word or line | `-p letter`, `-p word`, `-p line` |
| a colour for each word | `-m word`, or by name: `--words "hello=red,2=gold"` |
| large initials | `--initials gold` |
| colours that stream | `-a`, faster with `-a=2`, backwards with `-a=-0.5` |
| colour behind the letters | `-b navy` or any gradient |
| a few coloured words in a text | `spectre "{red}Stop{/} and {ocean}go{/}"` |

### The gradients

<p align="center"><img src="docs/gradients.svg" width="100%" alt="All 168 gradients with their names, in groups such as nature, fire, metal, neon, retro, science and theme"></p>

<details>
<summary><b>The colours that have a name</b></summary>
<br>

A colour can also be written as `#f80`, `rgb(255,136,0)`, `hsl(…)`, `oklch(…)` or a number of the 256-colour palette.

<p align="center"><img src="docs/colours.svg" width="100%" alt="All named colours"></p>

</details>

### The ways colours can run

<p align="center"><img src="docs/maps.svg" width="100%" alt="The word OK with colours running in all 33 ways"></p>

<p align="center"><img src="docs/title-depth.svg" width="100%" alt="Depth, in letters with solid sides"></p>

## Depth and decoration

<p align="center"><img src="docs/decorate.svg" width="100%" alt="The word Boo with a shadow, solid sides, an outline, a glow, a reflection, a frame, worn, rippled, filled with text and upside down"></p>

All of them can be combined with each other and with any font.

```sh
spectre -f doom -c lava --extrude=2 --box=double Doom
spectre --with rocket -c ember --glow Launch          # a drawing beside the text
```

### Frames

32 of them, around letters or around plain text. `ls | spectre box --box=window --title Files` works too.

<p align="center"><img src="docs/frames.svg" width="100%" alt="All 32 frames, from single and double lines to hearts, film and hazard tape"></p>

<p align="center"><img src="docs/title-looks.svg" width="100%" alt="Looks, in glowing neon"></p>

## Looks

A look is a finished design under one name: `spectre -l gold Winner`. Here are all 48.

<p align="center"><img src="docs/looks.svg" width="100%" alt="The word Boo in 48 looks, among them chrome, neon, gold, synthwave, candy, comic, royal, blood and blueprint"></p>

Add your own options behind it to change it, or keep a design of yours as a look in the [studio](#studio).

<p align="center"><img src="docs/title-art.svg" width="100%" alt="A cat next to the word Art"></p>

## Art

```sh
spectre art                               # the gallery, by theme
spectre art dragon castle                 # one or more pieces side by side
spectre art spooky                        # everything that matches a word
spectre art rocket -s 1.5 -c ember        # another size, other colours
spectre art galaxy --seed 7               # another galaxy
spectre image photo.jpg                   # your own pictures and GIFs
```

**➜ [See the whole gallery](docs/ART.md)**

### Drawings

<p align="center"><img src="docs/art-drawings.svg" width="100%" alt="A dragon, an owl, a cat, a castle, a wizard, a robot, a steam train, an octopus and a skull"></p>

Some more, as plain text:

<!-- $ spectre art drawing:haunted-house windmill moon-landing penguin drawing:lighthouse rose --width 98 -->
```text
                                                             \\\                 ///
                                                  .--.        \\\\             ////
        v       /\                  v           .'  .-'         \\\\  .---.  ////
                /  \        /\                  |  (              \\\/     \///
     v         /    \      /  \                 `.  `-.            /\\\   ///\
              /______\    /    \    v             `--'            /   \\O//   \
              |  __  |   /______\                                 |   //O\\   |
              | |##| |   | |##| |                                 | ///   \\\ |
              | |##| |___| |##| |____                            ///  .---.  \\\
             /|______|               \                         ////   | # |   \\\\
            / |      |  /\      /\    \                       ///     '---'     \\\
           /__|______|_/__\____/__\____\                          |           |
           |  __    __   ____    __    |                         |    .---.    |
           | |##|  |##| | __ |  |##|   |                         |    | # |    |
           | |##|  |##| ||##||  |##|   |                         |    '---'    |
     +     |            ||##||         |     +                  |     .---.     |
    _|_    |  __    __  ||##||   __    |    _|_                 |     |   |     |
   |RIP|   | |##|  |##| ||##||  |##|   |   |BOO|            *   |     |  o|     |   *     *
___|___|___|____________||__||_________|___|___|___        \|/ _|_____|___|_____|_ \|/ * \|/
 ~  ~ ~~ ~   ~  ~ ~    /______\   ~  ~~  ~ ~   ~  ~       ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
                     haunted-house                                      windmill

                                                                     .---.
                                                                    /     \
                                                                   |  o o  |
                                                                   |   <   |
     .        *           .              *        .                |  `-'  |
  *       .          .            .           .       *           /`.     .'\
               .          ____                 .                 /  .-"""-.  \
      .                  /    \        .   |#====.              /  /       \  \
           *         .  | (__) |           |=====`             /  |         |  \
                       _|______|_          |     .-.          |  |           |  |
   .          .       |  ||  ||  |         |    ( O )         |  |           |  |
                    __|__||__||__|__       |    /|_|\         |  |           |  |
        .          /   /  \  /  \   \      |     | |           \ |           | /
                  /   /    \/    \   \     |     | |            \|           |/
_________________/___/____________\___\____|_____/_\______        \         /
  .   o    .  ( )      .    O     .     o     .    ( )   .         `-.___.-'
      O   .        o    .       .    O      .   o      .          __|  | |  |__
  .       .   .       .     o       .     .        .             (____/   \____)
                       moon-landing                                penguin

                                                                         .-""""-.
                                                                      .-'  .--.  `-.
                           .                                        .'   .' .. `.   `.
                          / \                                      /    /  /  \  \    \
   `` -- .. __           /___\           __ .. -- ``              |    |  | () |  |    |
     -- -- -- -- -- --  | [*] |  -- -- -- -- -- --                |     \  \__/  /     |
   .. -- `` ``          |_____|          `` `` -- ..               \  .  `-.__.-'  .  /
                       /_______\                                    `. `-.      .-' .'
                        |     |                                       `-._`----'_.-'
                        |#####|                                           `-||-'
                        |#####|                                     ___     ||
                       |       |                                   /   `.   ||
                       |       |                                   \__   `. ||     ___
                       |#######|                                      `-.__\||   .'   \
                      |#########|                                           ||  /   __/
                  @@  |    _    |  @@                                       || |  .'
               @@@@@@ |   | |   | @@@@@@                                    ||_|-'
 ~~  ~  ~~  ~ @@@@@@@@|___|_|___|@@@@@@@@  ~  ~~~  ~  ~~                    ||
   ~~   ~  ~~~   ~  ~~   ~  ~~~   ~  ~~   ~~  ~   ~~  ~                     ||
                       lighthouse                                      rose
```

### Computed pictures

Drawn by a formula the moment you ask, at any size. Give them the whole window with `--width 200`.

<p align="center"><img src="docs/art-computed.svg" width="100%" alt="Saturn, a galaxy, a nautilus, a mandala, the moon, stained glass, mountains at sunset, a snowflake and a spirograph"></p>

### Sprites

1,648 pieces of pixel art from the game Dungeon Crawl Stone Soup: heroes, monsters, treasure, ghosts.

<p align="center"><img src="docs/art-sprites.svg" width="100%" alt="Dragons, knights, a lich, a demon, an apple and a glass gem in pixel art"></p>

### Logos

535 operating systems and distributions, for example `spectre art logo:debian`.

<p align="center"><img src="docs/art-logos.svg" width="100%" alt="The logos of Debian, Arch, Fedora, Ubuntu, macOS and NixOS"></p>

### Everyone can talk

<p align="center">
<img src="docs/say-owl.svg" width="32.5%" alt="An owl says: Who? You.">
<img src="docs/say-cat.svg" width="32.5%" alt="A cat thinks: Feed me">
<img src="docs/say-robot.svg" width="32.5%" alt="A robot shouts: Beep!">
</p>

```sh
fortune | spectre say --who dragon        # the dragon reads your fortune
```

<p align="center"><img src="docs/title-motion.svg" width="100%" alt="Motion, waving like a flag"></p>

## Motion

**➜ [See all 129 scenes and 100 effects move](docs/MOTION.md)**

### Scenes

<p align="center">
<img src="docs/scene-ghosts.svg" width="32.5%" alt="Ghosts drifting through the night">
<img src="docs/scene-matrix.svg" width="32.5%" alt="Green characters raining down">
<img src="docs/scene-fireworks.svg" width="32.5%" alt="Fireworks">
</p>
<p align="center">
<img src="docs/scene-campfire.svg" width="32.5%" alt="A campfire throwing sparks">
<img src="docs/scene-train.svg" width="32.5%" alt="A steam train passing by">
<img src="docs/scene-black-hole.svg" width="32.5%" alt="A black hole with its glowing disc">
</p>
<p align="center">
<img src="docs/scene-synthwave.svg" width="32.5%" alt="A drive into a synthwave sunset">
<img src="docs/scene-tesseract.svg" width="32.5%" alt="A four-dimensional cube turning">
<img src="docs/scene-planet.svg" width="32.5%" alt="The earth turning">
</p>
<p align="center">
<img src="docs/scene-spectre.svg" width="32.5%" alt="A ghost flying ahead of a rainbow">
<img src="docs/scene-torus-knot.svg" width="32.5%" alt="A knot turning in space">
<img src="docs/scene-invaders.svg" width="32.5%" alt="Space invaders">
</p>

```sh
spectre play                              # the list
spectre play donut -F                     # in the whole window
spectre play --shuffle --every 30         # a screen saver
spectre --scene aquarium -f slant Hello   # your text in front of a scene
```

### Effects

They bring text in, keep it moving and take it away. A comma joins them: `spectre fx type,neon,burn Goodbye`.

<p align="center">
<img src="docs/effect-type.svg" width="32.5%" alt="Letters being typed">
<img src="docs/effect-burn.svg" width="32.5%" alt="Letters burning">
<img src="docs/effect-rain-wave.svg" width="32.5%" alt="Letters raining down, then waving">
</p>
<p align="center">
<img src="docs/effect-matrix-shine.svg" width="32.5%" alt="Letters appearing out of green rain, then shining">
<img src="docs/effect-glitch.svg" width="32.5%" alt="Letters disturbed like a bad signal">
<img src="docs/effect-vortex.svg" width="32.5%" alt="Letters whirling into place">
</p>
<p align="center">
<img src="docs/effect-black-hole.svg" width="32.5%" alt="Letters falling into a black hole and out again">
<img src="docs/effect-wave.svg" width="32.5%" alt="Letters waving like a flag">
<img src="docs/effect-spotlight.svg" width="32.5%" alt="A light searching the letters">
</p>

### Spinners and clocks

`spectre spin moon Building -- make` turns a spinner while a command runs, then shows what the command printed. These
are all 141.

<p align="center"><img src="docs/spinners.svg" width="100%" alt="141 turning spinners with their names"></p>

```sh
spectre clock --zone Asia/Tokyo           # a big clock
spectre timer 5m Tea is ready             # a countdown
spectre stopwatch                         # with laps
```

<p align="center"><img src="docs/title-studio.svg" width="100%" alt="Studio, in a synthwave sunset with a reflection"></p>

## Studio

Start `spectre` without anything else, or double-click the file, and design with the arrow keys. Every font, colour,
effect and drawing previews as you move over it. The green line is the command for what you see: take it into your own
script.

<p align="center"><img src="docs/studio.svg" width="100%" alt="A recorded session: typing a text, browsing fonts, choosing a gradient and an effect"></p>

| Key | |
|:--|:--|
| `↓` `↑` `←` `→` | choose a setting and change it |
| `Enter` | open the list, then type to search it |
| `Ctrl R` | surprise me |
| `Ctrl Z` | undo |
| `Ctrl S` | save as a picture, film, text or source code |
| `Ctrl L` | keep it as a look of your own |
| `Ctrl K` | copy the command |

<p align="center"><img src="docs/title-unicode.svg" width="100%" alt="Unicode"></p>

## Letters to paste anywhere

𝓢𝓹𝓮𝓬𝓽𝓻𝓮 · 𝕾𝖕𝖊𝖈𝖙𝖗𝖊 · 𝕊𝕡𝕖𝕔𝕥𝕣𝕖 · Ⓢⓟⓔⓒⓣⓡⓔ · Sᴘᴇᴄᴛʀᴇ · Ｓｐｅｃｔｒｅ · ǝɹʇɔǝdS

`spectre style` writes your text with other characters of Unicode, in 71 styles, for chats, names and comments where
you cannot choose a font: `spectre style script Hello`. A plus joins two: `spectre style bold+underline Hello`.

<details>
<summary><b>All 71 styles</b></summary>

<!-- $ spectre style Spectre Art -->
```text
Text styles  plain characters you can paste anywhere: spectre style NAME your text

letters
  bold             𝐒𝐩𝐞𝐜𝐭𝐫𝐞 𝐀𝐫𝐭
  italic           𝑆𝑝𝑒𝑐𝑡𝑟𝑒 𝐴𝑟𝑡
  bold-italic      𝑺𝒑𝒆𝒄𝒕𝒓𝒆 𝑨𝒓𝒕
  script           𝒮𝓅ℯ𝒸𝓉𝓇ℯ 𝒜𝓇𝓉
  bold-script      𝓢𝓹𝓮𝓬𝓽𝓻𝓮 𝓐𝓻𝓽
  fraktur          𝔖𝔭𝔢𝔠𝔱𝔯𝔢 𝔄𝔯𝔱
  bold-fraktur     𝕾𝖕𝖊𝖈𝖙𝖗𝖊 𝕬𝖗𝖙
  double-struck    𝕊𝕡𝕖𝕔𝕥𝕣𝕖 𝔸𝕣𝕥
  sans             𝖲𝗉𝖾𝖼𝗍𝗋𝖾 𝖠𝗋𝗍
  sans-bold        𝗦𝗽𝗲𝗰𝘁𝗿𝗲 𝗔𝗿𝘁
  sans-italic      𝘚𝘱𝘦𝘤𝘵𝘳𝘦 𝘈𝘳𝘵
  sans-bold-italic 𝙎𝙥𝙚𝙘𝙩𝙧𝙚 𝘼𝙧𝙩
  monospace        𝚂𝚙𝚎𝚌𝚝𝚛𝚎 𝙰𝚛𝚝
  fullwidth        Ｓｐｅｃｔｒｅ　Ａｒｔ
  small-caps       Sᴘᴇᴄᴛʀᴇ Aʀᴛ
  superscript      Sᵖᵉᶜᵗʳᵉ ᴬʳᵗ
  subscript        Sₚₑcₜᵣₑ Aᵣₜ

badges
  circled          Ⓢⓟⓔⓒⓣⓡⓔ Ⓐⓡⓣ
  circled-dark     🅢🅟🅔🅒🅣🅡🅔 🅐🅡🅣
  squared          🅂🄿🄴🄲🅃🅁🄴 🄰🅁🅃
  squared-dark     🆂🅿🅴🅲🆃🆁🅴 🅰🆁🆃
  parenthesised    🄢⒫⒠⒞⒯⒭⒠ 🄐⒭⒯
  flags            🇸​🇵​🇪​🇨​🇹​🇷​🇪​ 🇦​🇷​🇹​
  keycaps          [S][p][e][c][t][r][e] [A][r][t]
  boxed            S⃞p⃞e⃞c⃞t⃞r⃞e⃞ ⃞A⃞r⃞t⃞
  ringed           S⃝p⃝e⃝c⃝t⃝r⃝e⃝ ⃝A⃝r⃝t⃝

lines
  underline        S̲p̲e̲c̲t̲r̲e̲ ̲A̲r̲t̲
  double-underline S̳p̳e̳c̳t̳r̳e̳ ̳A̳r̳t̳
  overline         S̅p̅e̅c̅t̅r̅e̅ ̅A̅r̅t̅
  strike           S̶p̶e̶c̶t̶r̶e̶ ̶A̶r̶t̶
  slash            S̸p̸e̸c̸t̸r̸e̸ ̸A̸r̸t̸
  wavy             S̰p̰ḛc̰t̰r̰ḛ ̰A̰r̰t̰
  dotted           Ṣp̣ẹc̣ṭṛẹ ̣Ạṛṭ
  arrows           S͢p͢e͢c͢t͢r͢e͢ ͢A͢r͢t͢
  zalgo-mild       S̼̍͗p͈̓͆e͚ͮͯc̖ͭ͋t̤ͫ̽r̗͆̈e͙ͫ̚ A̫ͬ͑r͔ͦ̍t͉ͯ͋
  zalgo            S̴̛̲̫̻̎́͂̉͛͌p̹͍̼͗͋ͪͨ̑ͭ͢͡e̛͓͔̞͂̋͒͆͛͛͞c̴̲͚̣̈̏̑̎ͦ̋́t̷̘̥͇ͯ̉͌͒̑̔͜r̸̪̪̹͑͌̍̈͂̉͢e̡͎̹͊̍͋̎͆̂̕ͅ A̴̡̮͇̹̍ͪ̓͗̋͋r̸̴̥͉͚ͪͮ̋ͧ͗ͯt̸̘̖̆͑̽̽ͮ́̀ͅ
  zalgo-max        S̷̡̖̝̩̱̫͔̤ͦ̃̀̀ͥͩ̐ͮͬ̇͐̊̒̈͐͜p̸̢̯͍̗̲̖̣͎ͭ̿̀͛̆̀̈̏̾ͮ̉̃̂̒͞͞ȅ̴̶͓̟̠͇̼͙͈͑̐̀̎̓̊ͪ̂͋ͣ̄͊ͤ̽͜c̸̸̵̫̤̹̘͔̱̱ͫ̈̎̀͂̌̉̅ͤ̄̊ͯͯͫ̚t̶͇͚̣̥̘̙̺͐̄̄̀͆̏ͣͭ́̂̂ͤͥ̄̏̕͡r̷̠̗̫̳̦̤̥̂̂́̀̅̃ͭ̑͒̒ͨͣ͋́̇̕͢ḛ̷̷͍̲͈̣̦̑͑̎̃̆́͑ͪ́̂ͥ̓ͩ̚͝͞ͅ A̘̤̯̺̼͖̬ͯ̿̌ͭ͒ͨ̃ͣ͆̽̃͑̀̊̊͢͢͝r̷̢̪̤͈̺̟͓̯̄̈͑̈ͧͮ̾̋̊͋̊ͤͨ̚͝͞t̸̡͔̲̙͖̩͉̲̎ͨ͋̿́͗ͨ͌̿̓̇ͣ̀̈͛͝

tricks
  upside-down      ʇɹ∀ ǝɹʇɔǝdS
  mirror           ƚɿA ɘɿƚɔɘqƧ
  reverse          trA ertcepS
  leet             5p3c7r3 4r7
  hacker           Ѕрёстгё Дгт
  greek            Σρεςτγε Αγτ
  runes            ᛊᛈᛖᚲᛏᚱᛖ ᚨᚱᛏ
  currency         ₴₱ɇ₵₮ɽɇ ₳ɽ₮
  faux-asian       丂卩乇匚ㄒ尺乇 卂尺ㄒ
  accents          Ṡṗëċẗṙë Äṙẗ
  spaced           S p e c t r e   A r t
  dots             S·p·e·c·t·r·e· ·A·r·t
  hearts           S♥p♥e♥c♥t♥r♥e♥ ♥A♥r♥t
  sparkles         ✧･ﾟ: *✧･ﾟ:* Spectre Art *:･ﾟ✧*:･ﾟ✧
  stars            ★·.·´¯`·.·★ Spectre Art ★·.·´¯`·.·★
  waves            ·.¸¸.·´¯`·.¸¸.· Spectre Art ·.¸¸.·´¯`·.¸¸.·
  brackets         【Spectre Art】

codes
  morse            ... .--. . -.-. - .-. . / .- .-. -
  nato             Sierra Papa Echo Charlie Tango Romeo Echo  Alfa Romeo Tango
  braille          ⠠⠎⠏⠑⠉⠞⠗⠑⠀⠠⠁⠗⠞
  binary           01010011 01110000 01100101 01100011 01110100 01110010 01100101 00100000 01000001 01110010 01110100
  octal            123 160 145 143 164 162 145 040 101 162 164
  decimal          83 112 101 99 116 114 101 32 65 114 116
  hex              53 70 65 63 74 72 65 20 41 72 74
  rot13            Fcrpger Neg
  rot47            $A64EC6 pCE
  atbash           Hkvxgiv Zig
  pig-latin        Ectrespay Artway

case
  upper            SPECTRE ART
  lower            spectre art
  spongebob        sPeCtRe ArT
  kebab            spectre-art
  snake            spectre_art
  clap             Spectre 👏 Art
```

</details>

<p align="center"><img src="docs/title-save.svg" width="100%" alt="Save, in large pixels"></p>

## Save it

Add `-o` and a file name to anything, still or moving. The ending decides what it becomes.

| What | Endings |
|:--|:--|
| **Pictures and films** | `svg` · `png` (moving ones as APNG) · `gif` · `html` · `cast` for asciinema |
| **Text** | `txt` · `ansi` · `ans` for ANSI art viewers · `irc` · `discord` · `md` · `json` |
| **Scripts that show it anywhere, without Spectre** | `sh` · `ps1` |
| **Source code with the text in it** | `py` · `js` · `go` · `c` · `java` · `rs` · `cs` · `rb` |

```sh
spectre -l gold Winner -o winner.svg      # sharp at any size, like the pictures here
spectre fx fire Hot -o hot.gif
spectre play matrix --secs 4 -o matrix.png
spectre -f doom Ready -o Banner.java
spectre -l ghost Welcome -o motd.sh
spectre spin moon Building -o moon.gif
spectre colors -o colors.png              # lists and help pages too
```

It reads as well: `spectre view art.ans` shows ANSI art, NFO files and recordings, if you like at the speed of a
modem with `--baud 9600`.

## Recipes

```sh
spectre -q -l ghost "Hello $USER"                    # a greeting for your ~/.zshrc or ~/.bashrc
date +%H:%M | spectre -f future -c mint              # any text can be piped in
git log --oneline | spectre paint -c ocean           # colour what other programs print
tail -f app.log | spectre paint --stream             # even while it is still coming
spectre spin dots Installing -- npm install          # something to look at while you wait
spectre rule wave "Results" -c sunset                # a line between two parts
spectre image cat.gif --width 60                     # a GIF as characters, moving
spectre image photo.jpg --palette gameboy --dither bayer
spectre config set font slant                        # your favourite becomes the default
```

<p align="center"><img src="docs/title-reference.svg" width="100%" alt="Manual, set like the front page of a newspaper"></p>

## Manual

<details>
<summary><b>All 30 commands</b></summary>

<!-- $ spectre help -->
```text
╔═╗╔═╗╔═╗╔═╗╔╦╗╦═╗╔═╗
╚═╗╠═╝║╣ ║   ║ ╠╦╝║╣
╚═╝╩  ╚═╝╚═╝ ╩ ╩╚═╚═╝
Graphics 2.0.1 · text, art and animation for the terminal

  spectre TEXT…  [options]
  spectre COMMAND …

Create
  text        write text in big letters (the word "text" may be left out)
  studio      design interactively, with live preview
  art         show drawings, sprites, logos and computed pictures
  image       turn a picture or GIF into characters
  say         let a drawing speak
  box         put a frame around text
  rule        draw a dividing line
  style       restyle text with Unicode letters to paste anywhere

Set in motion
  play        play moving scenes
  fx          bring text to life with effects
  spin        show a spinner, or keep one turning while a command runs
  clock       a big clock
  timer       count down
  stopwatch   count up, with laps

Discover
  fonts       browse and search the fonts
  colors      show gradients and colours
  maps        show the ways colours can run across letters
  looks       show the ready-made looks
  info        details about a font, drawing, scene, effect or gradient
  random      surprise me
  demo        a guided tour

Tools
  paint       colour the output of other programs
  view        show ANSI art (ans, nfo, diz, bin, xb, adf, tnd, pcb) and asciinema recordings
  convert     write any font as a FIGlet font, at any size
  config      keep your favourite options
  doctor      check what this terminal can show
  completion  tab completion for bash, zsh, fish or powershell
  credits     the people and licences behind the fonts and art
  version     print the version
  help        explain a command or a topic

Try
  spectre Hello
  spectre -f slant -c sunset Hello
  spectre -l neon Open
  spectre fx decrypt Top secret
  spectre play aquarium
  spectre demo

spectre help COMMAND explains one command; spectre help options lists every option.
```

</details>

<details>
<summary><b>All options</b></summary>

<!-- $ spectre help options -->
```text
Text
  -f, --font NAME           font by name, id or file; several names separated by commas take turns
      --font-per WHAT       with several fonts: change by letter, word or line
  -s, --size SIZE           2, 1.5, 50%, 12r (rows), tiny … giant, fit (as wide as the window) or
                            full
      --rows N              exact height of a line of text
  -w, --width N             wrap at N columns; 0 never wraps
      --align SIDE          left, center or right
  -C, --center              put the result in the middle of the window
      --case HOW            change letter case: upper, lower, title, sentence, swap, alternate
      --gap N               extra columns between letters, may be negative
      --line-gap N          extra rows between lines, may be negative
      --vertical            one letter under the other
      --mode MODE           how scalable fonts and pictures are drawn: auto, half, smooth, quad,
                            sextant, octant, braille, full, shade, ascii, ink, contour, rounded,
                            heavy, double
      --smush HOW           letter fitting for character fonts: full, fit, smush, overlap or a
                            FIGlet number
      --weight N            stroke thickness for vector fonts, 1 is normal
      --slant N             lean, in columns per row
      --ink CHARS           characters for the ink mode
      --line-style N        line characters of TheDraw outline fonts, 0-18
      --raw                 take {braces} and \n in the text literally

Colour
  -c, --color PAINT         a gradient (sunset), a colour (red, #f80) or your own blend
                            (red,gold,#08f)
  -m, --map MAP             how the colours run: horizontal, vertical, diagonal, radial, letter,
                            plasma … (spectre maps)
  -p, --per WHAT            start the colours over for every letter, word or line
      --repeat N            run through the colours N times
      --shift N             start part of the way in, 0-1
      --angle DEG           direction of the colours in degrees
      --fine                colour the upper and lower half of blocks separately
      --tint                recolour art that has colours of its own
      --chars LIST          colours for single letters: a=red,XY=gold
      --words LIST          colours for single words, named or counted: hello=red,2=gold
      --initials PAINT      colours for the first letter of every word
  -b, --back PAINT          colours behind the letters
      --back-map MAP        how the background colours run
      --back-all            fill the gaps between letters too
      --attr LIST           bold, dim, italic, underline, blink, reverse, strike
      --on WHAT             keep named gradients readable on a dark or light background; any leaves
                            them as they are

Decoration
      --box[=STYLE]         frame: single, rounded, heavy, double, double-side, double-top, dashed,
                            dotted, ascii, stars, hash, block, inner, outer, shade, wave, zigzag,
                            stitch, corners, brackets, beads, vines, film, window, scroll, hearts,
                            notes, lines, arrows, chain, hazard, checker
      --box-color PAINT     colours of the frame
      --title TEXT          caption in the top edge of the frame
      --footer TEXT         caption in the bottom edge
      --pad N[,N]           space inside the frame: columns, rows
      --inside COLOR        background inside the frame
      --shadow[=X,Y]        drop shadow; also takes a character and a colour: 2,1,░,navy
      --extrude[=N]         solid sides, N steps deep; add ,left ,up or ,straight
      --outline[=STYLE]     line around every shape (single, rounded, heavy, double)
      --hollow              only the outline, with nothing inside
      --reflect[=SHARE]     fading mirror image below
      --glow[=N]            halo of light, N cells wide
      --fill TEXT           build the letters out of this text
      --wear[=SHARE]        chip away some of the ink
      --flip WAY            mirror: h, v or both
      --rotate DEG          turn by 90, 180 or 270 degrees
      --ripple[=N]          bend along a wave N rows high
      --with ART            put a drawing next to the text (spectre art)
      --with-at WHERE       where the drawing goes: left, right, above or below

Motion
  -a, --animate[=SPEED]     let the colours flow; negative runs backwards
  -x, --fx LIST             text effects, for example decrypt or type,neon,burn (spectre fx)
      --scene NAME          play a moving scene behind it (spectre play)
      --speed N             faster or slower, 1 is normal
      --secs N              stop after N seconds
      --hold N              seconds between the opening and closing effect
      --fps N               frames per second
  -F, --full                use the whole window

Pictures
      --ramp CHARS          characters from dark to light, or: short, long, blocks, digits,
                            letters, binary …
      --edges               draw outlines with / \ | - in the ascii mode
      --palette NAME        limit the colours: cga, ega, gameboy, c64, nes, pico8 …, or a list of
                            colours
      --dither HOW          hide a small palette: none, floyd, atkinson, sierra, bayer, noise
      --invert              negative
      --bright N            brighter or darker, -1 to 1
      --contrast N          more or less contrast, -1 to 5
      --gamma N             lift the shadows (above 1) or deepen them
      --saturation N        more or less colour, -1 to 5
      --aspect N            height of your terminal's characters over their width, normally 2
      --hd[=HOW]            real pixels on terminals that can show them: kitty, iterm or sixel

Speech
      --who ART             who is talking: any piece of art (spectre art)
      --bubble STYLE        say, think, shout, whisper, cow, or any frame style
      --side WHERE          where the bubble goes: top or right

Scenes
      --density N           how busy the scene is, 1 is normal
      --shuffle             go through all scenes in random order, like a screen saver
      --every SECS          seconds per scene when shuffling
      --art NAME            drawing for scenes that carry one

Clock
      --12h                 twelve-hour clock
      --no-seconds          hours and minutes only
      --no-date             leave out the date
      --zone NAME           time zone such as UTC or Asia/Tokyo
      --message TEXT        what to show when the timer ends

Viewing
      --baud N              draw at modem speed, for example 9600
      --stream              colour lines as they arrive (spectre paint)

Catalogue
      --text TEXT           words to show in previews and scenes
      --system              include the TrueType fonts installed on this computer

Output
  -l, --look NAME           ready-made combination of options (spectre looks)
  -o, --out FILE            save to a file: txt, ansi, ans, png, gif, svg, html, cast, sh, ps1,
                            irc, discord, md, json, go, c, java, js, py, rs, cs, rb
      --as FORMAT           file format when the name does not tell; without --out it goes to
                            standard output
      --zoom N              size of saved pictures, 1-8
      --bg COLOR            background of saved pictures, or none for see-through
      --margin N            empty cells around the result
      --depth N             colours to use: auto, mono, 16, 256 or true
      --ascii               use plain ASCII characters only
      --seed N              repeat a random result
      --list                print bare names, one per line
  -q, --quiet               leave out hints and captions
      --still               save one picture of something that moves: the end of it, or the moment
                            given with --secs
      --loops N             times a saved animation repeats; 0 is for ever
  -h, --help                explain a command
      --version             print the version
```

</details>

<details>
<summary><b>Colours in detail</b></summary>

<!-- $ spectre help colors -->
```text
Colour
-c takes a gradient, a colour, or a list of colours to blend.

  spectre -c sunset Hello
  spectre -c "#ff8800" Hello
  spectre -c red,gold,white Hello
  spectre -c red,white,blue:hard Hello      bands instead of a blend
  spectre -c sunset:reverse Hello           back to front

-m says how the colours run across the letters.

  spectre -c fire -m vertical Hello         streaks top to bottom
  spectre -c ocean -m diagonal Hello        corner to corner
  spectre -c rainbow -m letter Hello        one colour per letter
  spectre -c pride -m word "one per word"
  spectre -c lava -m plasma Hello

-p starts the colours over for every letter, word or line, so each letter can
carry the whole gradient.

  spectre -c rainbow -m vertical -p letter Hello

-a sets the colours in motion; they stream through the letters.

  spectre -c neon -a Hello
  spectre -c fire -m flames -a=0.8 Hello

-b colours the background, --chars and {tags} colour single letters, --fine
doubles the vertical resolution inside solid blocks.
```

</details>

<details>
<summary><b>Tags inside a text</b></summary>

<!-- $ spectre help markup -->
```text
Markup
Tags in braces colour part of a text. {/} ends the latest one.

  spectre "{red}Stop{/} and {green}go{/}"
  spectre "{ocean}cool{/} {inferno}hot{/}"
  spectre "{bold}loud{/} {red bold underline}several at once{/}"
  spectre "{bg:navy}{yellow}on blue{/}{/}"
  spectre "{font:slant}two{/} {font:doom}fonts{/}"

Any colour, gradient or attribute (bold dim italic underline blink reverse
strike) works as a tag. {{ is a literal brace. \n starts a new line.
--raw switches all of this off.

Single letters can be coloured without tags:

  spectre --chars "a=red,xyz=gold,!=#f0f" "amazing xyz!"
```

</details>

<details>
<summary><b>File formats</b></summary>

<!-- $ spectre help files -->
```text
Files  name one with -o, and the ending decides the format
  txt              plain text, no colour
  ansi             coloured text for modern terminals (UTF-8), show it with cat
  ans              classic ANSI art: 16 colours, CP437, with a SAUCE record
  png       moves  picture; animated PNG when it moves
  gif       moves  picture or animation, plays everywhere
  svg       moves  sharp at any size, moving or still
  html      moves  web page with selectable text, moving or still
  cast      moves  asciinema recording
  sh        moves  shell script that shows or plays it, nothing to install
  ps1       moves  the same for PowerShell
  irc              mIRC colour codes for chat
  discord          coloured code block to paste into Discord
  md               Markdown code block
  json      moves  every cell with its colours, for other programs
  go               string constant for Go
  c                string constant for C and C++
  java             string constant for Java
  js               string constant for JavaScript and TypeScript
  py               string constant for Python
  rs               string constant for Rust
  cs               string constant for C#
  rb               string constant for Ruby

  spectre -c gold Winner -o winner.png
  spectre fx fire Hot -o hot.gif
  spectre play donut --secs 6 -o donut.svg
  spectre -f slant Hello -o banner.go       source code for your own program
  spectre Hello --as html > hello.html

--zoom sets the size of pictures, --bg their background (none is see-through),
--fps and --secs the smoothness and length of animations, --loops how often
they repeat.
```

</details>

**Terminals.** Spectre finds out what yours can do and uses it: full colour, 256 colours, 16 or none, Unicode or plain
ASCII, light or dark background. It follows `NO_COLOR` and `FORCE_COLOR`. In kitty, iTerm2 and terminals with Sixel,
`--hd` shows real pixels. Into a pipe goes plain text, unless you add `--depth true`.

**Settings.** `spectre config` shows them, `spectre config path` tells where the file is. Fonts in the folder `fonts`
next to it can be used by name.

**In a Go program**

```go
import spectre "github.com/Demon-SrinivasanV/Spectre-Graphics/v2"

banner, err := spectre.Render("-f", "slant", "-c", "fire", "Hello") // text with colour codes
code := spectre.Run("play", "donut", "--secs", "5")                 // straight to the terminal
```

The words are those of the command line. For other languages, save the finished banner as source code, for example
with `-o banner.py`.

## Behind the scenes

| Folder | |
|:--|:--|
| `cmd/spectre` | the program |
| `internal/app` | commands, options, players and the studio |
| `internal/font` `raster` `grid` | reading, scaling and drawing fonts |
| `internal/col` `paint` `deco` `fx` | colour, decoration and effects |
| `internal/art` `scene` `spin` `style` | the gallery, scenes, spinners and Unicode styles |
| `internal/pix` `term` | files and terminals |
| `assets` | drawings, credits, and the archive with all fonts and art |
| `docs` `tools` | this page and the catalogue, and what makes them |

```sh
go test ./...                             # all tests
go run ./tools/docs                       # draw every picture of this page and the catalogue again
go run ./tools/release                    # build for all 41 systems, into dist/
```

A tag such as `v2.0.0` publishes a release. Fonts, art and scenes are welcome; please say who made them and under
which terms they may be shared.

**Version 1** was called Console Graphics, a single Java file by Demon-SrinivasanV with a hand-made font and a set of
ASCII drawings. It is kept as [`Console_Graphics_v1.java`](Console_Graphics_v1.java), still runs with
`java Console_Graphics_v1.java` (Java 11 or newer), and
[its README](https://github.com/Demon-SrinivasanV/Spectre-Graphics/blob/a748162/README.md) is in the history. The font
lives on as `spectre -f classic Hello`, and the drawings, now in colour, as `spectre art originals`.

## Credits

Made by **Demon-SrinivasanV** ([GitHub](https://github.com/Demon-SrinivasanV)). The program is under the
[MIT licence](LICENSE).

The fonts and part of the art were made by many people over almost sixty years. The [credits](assets/CREDITS.md) name
them, give the licences, and say which collections were always passed around without one. If something of yours is in
here and you want it credited in another way or taken out, please open an issue.

<!-- $ spectre say --who boo "Boo! Thank you for scrolling this far." --width 60 -->
```text
╭────────────────────────────────────────╮
│ Boo! Thank you for scrolling this far. │
╰────────────────────────────────────────╯
    ╲
     ╲
    .-""""-.
   /  o  o  \
  |    __    |
  |   (__)   |   b o o !
  |          |
  |  .    .  |
   \/ \/\/ \/
```
