    [31m<img width="150px" src="https://cdn.[0m
    [31mrawgit.com/MichaelMure/git-bug/maste[0m
    [31mr/misc/logo/logo-alpha-flat-bg.svg"/[0m
    [31m                 >[0m

    ╔══════════════════════════════════╗
    ║             git-bug              ║
    ╚══════════════════════════════════╝

    [![Build Status][1]][2]
    [![Backers on Open
    Collective][3]][4] [![Sponsors on
    Open Collective][5]][6] [![License:
    GPL v3][7]][8]
    [![GoDoc][9]][10]
    [![Go Report Card][11]][12]
    [![Gitter chat][13]][14]

    [1]: https://travis-ci.org/MichaelMu
    re/git-bug.svg?branch=master
    [2]: https://travis-ci.org/MichaelMu
    re/git-bug
    [3]: https://opencollective.com/git-
    bug/backers/badge.svg
    [4]: #backers
    [5]: https://opencollective.com/git-
    bug/sponsors/badge.svg
    [6]: #sponsors
    [7]: https://img.shields.io/badge/Li
    cense-GPLv3+-blue.svg
    [8]:
    http://www.gnu.org/licenses/gpl-3.0
    [9]: https://godoc.org/github.com/Mi
    chaelMure/git-bug?status.svg
    [10]: https://godoc.org/github.com/M
    ichaelMure/git-bug
    [11]: https://goreportcard.com/badge
    /github.com/MichaelMure/git-bug
    [12]: https://goreportcard.com/repor
    t/github.com/MichaelMure/git-bug
    [13]: https://badges.gitter.im/gitte
    rHQ/gitter.png
    [14]:
    https://gitter.im/the-git-bug/Lobby

    [44;3mgit-bug[0m is a bug tracker that:

    [32m• [0m[1mfully embed in git[0m: you only need
      your git repository to have a bug
      tracker
    [32m• [0m[1mis distributed[0m: use your normal
      git remote to collaborate, push
      and pull your bugs !
    [32m• [0m[1mworks offline[0m: in a plane or under
      the sea ? keep reading and writing
      bugs
    [32m• [0m[1mprevent vendor locking[0m: your usual
      service is down or went bad ? you
      already have a full backup
    [32m• [0m[1mis fast[0m: listing bugs or opening
      them is a matter of milliseconds
    [32m• [0m[1mdoesn't pollute your project[0m: no
      files are added in your project
    [32m• [0m[1mintegrate with your tooling[0m: use
      the UI you like (CLI, terminal,
      web) or integrate with your
      existing tools through the CLI or
      the GraphQL API
    [32m• [0m[1mbridge with other bug trackers[0m:
      [bridges][15] exist to import and
      soon export to other trackers.

    [15]: #bridges

    🚧  This is now more than a proof of
    concept, but still not fully stable.
    Expect dragons and unfinished
    business. 🚧

    [32;1m1 Install[0m

    [31m<details><summary>go[0m
    [31mget</summary></details>[0m[31m<summary>go[0m
    [31mget</summary>[0mgo get[31m<summary>go[0m
    [31mget</summary>[0m[31m<details><summary>go[0m
    [31mget</summary></details>[0m

    [32;1m┃ [0mgo get -u
    [32;1m┃ [0mgithub.com/MichaelMure/git-bug

    If it's not done already, add golang
    binary directory in your PATH:

    [32;1m┃ [0m[32mexport[0m [34mPATH[0m[1m[30m=[0m[34m$PATH[0m:[1m[32m$([0mgo env
    [32;1m┃ [0mGOROOT[1m[32m)[0m/bin:[1m[32m$([0mgo env GOPATH[1m[32m)[0m/bin

    [31m<details><summary>Pre-compiled binar[0m
    [31mies</summary></details>[0m[31m<summary>Pre-[0m
    [31mcompiled[0m
    [31mbinaries</summary>[0mPre-compiled
    binaries[31m<summary>Pre-compiled binari[0m
    [31mes</summary>[0m[31m<details><summary>Pre-co[0m
    [31mmpiled binaries</summary></details>[0m

    [32m1. [0mGo to the [release page][16] and
       download the appropriate binary
       for your system.
    [32m2. [0mCopy the binary anywhere in your
       PATH
    [32m3. [0mRename the binary to [44;3mgit-bug[0m (or
       [44;3mgit-bug.exe[0m on windows)

    [16]: https://github.com/MichaelMure
    /git-bug/releases/latest

    That's all !

    [31m<details><summary>Linux packages</su[0m
    [31mmmary></details>[0m[31m<summary>Linux[0m
    [31mpackages</summary>[0mLinux
    packages[31m<summary>Linux packages</sum[0m
    [31mmary>[0m[31m<details><summary>Linux[0m
    [31mpackages</summary></details>[0m

    [32m• [0m[Archlinux (AUR)][17]

    [17]: https://aur.archlinux.org/pack
    ages/?K=git-bug

    [32;1m2 CLI usage[0m

    Create a new identity:

    [32;1m┃ [0mgit bug user create

    Create a new bug:

    [32;1m┃ [0mgit bug add

    Your favorite editor will open to
    write a title and a message.

    You can push your new entry to a
    remote:

    [32;1m┃ [0mgit bug push [<remote>]

    And pull for updates:

    [32;1m┃ [0mgit bug pull [<remote>]

    List existing bugs:

    [32;1m┃ [0mgit bug ls

    Filter and sort bugs using a
    [query][18]:

    [18]: doc/queries.md

    [32;1m┃ [0mgit bug ls "status:open sort:edit"

    You can now use commands like [44;3mshow[0m,
    [44;3mcomment[0m, [44;3mopen[0m or [44;3mclose[0m to display
    and modify bugs. For more details
    about each command, you can run [44;3mgit[0m
    [3;44mbug <command> --help[0m or read the
    [command's documentation][19].

    [19]: doc/md/git-bug.md

    [32;1m3 Interactive terminal UI[0m

    An interactive terminal UI is
    available using the command [44;3mgit bug[0m
    [3;44mtermui[0m to browse and edit bugs.

    ![Termui recording][20]


    [20]:
    testdata_media/termui_recording.gif

    [32;1m4 Web UI (status: WIP)[0m

    You can launch a rich Web UI with
    [44;3mgit bug webui[0m.

    ![Web UI screenshot 1][21]

    ![Web UI screenshot 2][22]

    [21]: testdata_media/webui1.png
    [22]: testdata_media/webui2.png

    This web UI is entirely packed
    inside the same go binary and serve
    static content through a localhost
    http server.

    The web UI interact with the backend
    through a GraphQL API. The schema is
    available [here][23].

    [23]: graphql/

    [32;1m5 Bridges[0m

    [92m5.1 Importer implementations[0m

    ┌──────────┬───────────┬───────────┐
    │          │Github     │ Launchpad │
    ╞══════════╪═══════════╪═══════════╡
    │[1mincrementa[0m│:heavy_chec│    :x:    │
    │[1ml[0m[31m<br/>[0m(can│k_mark:    │           │
    │import    │           │           │
    │more than │           │           │
    │once)     │           │           │
    ├──────────┼───────────┼───────────┤
    │[1mwith resum[0m│:x:        │    :x:    │
    │[1me[0m[31m<br/>[0m(dow│           │           │
    │nload only│           │           │
    │new data) │           │           │
    ├──────────┼───────────┼───────────┤
    │[1midentities[0m│:heavy_chec│:heavy_chec│
    │          │k_mark:    │  k_mark:  │
    ├──────────┼───────────┼───────────┤
    │identities│:x:        │    :x:    │
    │update    │           │           │
    ├──────────┼───────────┼───────────┤
    │[1mbug[0m       │:heavy_chec│:heavy_chec│
    │          │k_mark:    │  k_mark:  │
    ├──────────┼───────────┼───────────┤
    │comments  │:heavy_chec│:heavy_chec│
    │          │k_mark:    │  k_mark:  │
    ├──────────┼───────────┼───────────┤
    │comment   │:heavy_chec│    :x:    │
    │editions  │k_mark:    │           │
    ├──────────┼───────────┼───────────┤
    │labels    │:heavy_chec│    :x:    │
    │          │k_mark:    │           │
    ├──────────┼───────────┼───────────┤
    │status    │:heavy_chec│    :x:    │
    │          │k_mark:    │           │
    ├──────────┼───────────┼───────────┤
    │title     │:heavy_chec│    :x:    │
    │edition   │k_mark:    │           │
    ├──────────┼───────────┼───────────┤
    │[1mautomated[0m │:x:        │    :x:    │
    │[1mtest suite[0m│           │           │
    └──────────┴───────────┴───────────┘
    [92m5.2 Exporter implementations[0m

    Todo !

    [32;1m6 Internals[0m

    Interested by how it works ? Have a
    look at the [data model][24] and the
    [internal bird-view][25].

    [24]: doc/model.md
    [25]: doc/architecture.md

    [32;1m7 Misc[0m

    [32m• [0m[Bash completion][26]
    [32m• [0m[Zsh completion][27]
    [32m• [0m[ManPages][28]

    [26]: ../misc/bash_completion
    [27]: ../misc/zsh_completion
    [28]: doc/man

    [32;1m8 Planned features[0m

    [32m• [0mmedia embedding
    [32m• [0mexporter to github issue
    [32m• [0mextendable data model to support
      arbitrary bug tracker
    [32m• [0minflatable raptor

    [32;1m9 Contribute[0m

    PRs accepted. Drop by the [Gitter
    lobby][29] for a chat or browse the
    issues to see what is worked on or
    discussed.

    [29]:
    https://gitter.im/the-git-bug/Lobby

    Developers unfamiliar with Go may
    try to clone the repository using
    "git clone". Instead, one should
    use:

    [32;1m┃ [0mgo get -u
    [32;1m┃ [0mgithub.com/MichaelMure/git-bug

    The git repository will then be
    available:

    [32;1m┃ [0m[3m[36m# Note that $GOPATH defaults to[0m
    [32;1m┃ [0m[3;36m$HOME/go[0m
    [32;1m┃ [0m$ [32mcd[0m [34m$GOPATH[0m/src/github.com/Michae
    [32;1m┃ [0mlMure/git-bug/

    You can now run [44;3mmake[0m to build the
    project, or [44;3mmake install[0m to install
    the binary in [44;3m$GOPATH/bin/[0m.

    To work on the web UI, have a look
    at [the dedicated Readme.][30]

    [30]: webui/Readme.md

    [32;1m10 Contributors :heart:[0m

    This project exists thanks to all
    the people who contribute.
    [31m<a href="https://github.com/MichaelM[0m
    [31mure/git-bug/graphs/contributors">[0m[31m<im[0m
    [31mg src="https://opencollective.com/gi[0m
    [31mt-bug/contributors.svg?width=890&but[0m
    [31mton=false" />[0m[31m</a>[0m

    [32;1m11 Backers[0m

    Thank you to all our backers! 🙏
    [[Become a backer][31]]

    [31]: https://opencollective.com/git
    -bug#backer

    [31m<a href="https://opencollective.com/[0m
    [31mgit-bug#backers"[0m
    [31mtarget="_blank">[0m[31m<img src="https://op[0m
    [31mencollective.com/git-bug/tiers/backe[0m
    [31mr.svg?width=890">[0m[31m</a>[0m

    [32;1m12 Sponsors[0m

    Support this project by becoming a
    sponsor. Your logo will show up here
    with a link to your website.
    [[Become a sponsor][32]]

    [32]: https://opencollective.com/git
    -bug#sponsor

    [31m<a href="https://opencollective.com/[0m
    [31mgit-bug/sponsor/0/website"[0m
    [31mtarget="_blank">[0m[31m<img src="https://op[0m
    [31mencollective.com/git-bug/tiers/spons[0m
    [31mor/0/avatar.svg">[0m[31m</a>[0m
    [31m<a href="https://opencollective.com/[0m
    [31mgit-bug/sponsor/1/website"[0m
    [31mtarget="_blank">[0m[31m<img src="https://op[0m
    [31mencollective.com/git-bug/tiers/spons[0m
    [31mor/1/avatar.svg">[0m[31m</a>[0m
    [31m<a href="https://opencollective.com/[0m
    [31mgit-bug/sponsor/2/website"[0m
    [31mtarget="_blank">[0m[31m<img src="https://op[0m
    [31mencollective.com/git-bug/tiers/spons[0m
    [31mor/2/avatar.svg">[0m[31m</a>[0m
    [31m<a href="https://opencollective.com/[0m
    [31mgit-bug/sponsor/3/website"[0m
    [31mtarget="_blank">[0m[31m<img src="https://op[0m
    [31mencollective.com/git-bug/tiers/spons[0m
    [31mor/3/avatar.svg">[0m[31m</a>[0m
    [31m<a href="https://opencollective.com/[0m
    [31mgit-bug/sponsor/4/website"[0m
    [31mtarget="_blank">[0m[31m<img src="https://op[0m
    [31mencollective.com/git-bug/tiers/spons[0m
    [31mor/4/avatar.svg">[0m[31m</a>[0m
    [31m<a href="https://opencollective.com/[0m
    [31mgit-bug/sponsor/5/website"[0m
    [31mtarget="_blank">[0m[31m<img src="https://op[0m
    [31mencollective.com/git-bug/tiers/spons[0m
    [31mor/5/avatar.svg">[0m[31m</a>[0m
    [31m<a href="https://opencollective.com/[0m
    [31mgit-bug/sponsor/6/website"[0m
    [31mtarget="_blank">[0m[31m<img src="https://op[0m
    [31mencollective.com/git-bug/tiers/spons[0m
    [31mor/6/avatar.svg">[0m[31m</a>[0m
    [31m<a href="https://opencollective.com/[0m
    [31mgit-bug/sponsor/7/website"[0m
    [31mtarget="_blank">[0m[31m<img src="https://op[0m
    [31mencollective.com/git-bug/tiers/spons[0m
    [31mor/7/avatar.svg">[0m[31m</a>[0m
    [31m<a href="https://opencollective.com/[0m
    [31mgit-bug/sponsor/8/website"[0m
    [31mtarget="_blank">[0m[31m<img src="https://op[0m
    [31mencollective.com/git-bug/tiers/spons[0m
    [31mor/8/avatar.svg">[0m[31m</a>[0m
    [31m<a href="https://opencollective.com/[0m
    [31mgit-bug/sponsor/9/website"[0m
    [31mtarget="_blank">[0m[31m<img src="https://op[0m
    [31mencollective.com/git-bug/tiers/spons[0m
    [31mor/9/avatar.svg">[0m[31m</a>[0m

    [32;1m13 License[0m

    Unless otherwise stated, this
    project is released under the
    [GPLv3][33] or later license ©
    Michael Muré.

    [33]: LICENSE

    The git-bug logo by [Viktor
    Teplov][34] is released under the
    [Creative Commons Attribution 4.0
    International (CC BY 4.0)][35]
    license © Viktor Teplov.

    [34]: https://github.com/vandesign
    [35]: ../misc/logo/LICENSE

