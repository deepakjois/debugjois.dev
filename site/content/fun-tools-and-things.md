### Fun Tools and Things

Exploring how AI changes the way we build software, one curiosity-driven experiment at a time.

#### Jan 2027

- [![The Cottongeeks logo on the homepage](/projects/cottongeeks-platform.webp) Cottongeeks website platform](https://github.com/cottongeeks/platform)

  Fully self-contained repository for operating my boutique consultancy ([Cottongeeks](https://www.cottongeeks.com/)) website - markdown → html conversion, [TIL blog](https://til.cottongeeks.com/), an admin interface to edit text, and the infra code to host it all in AWS S3 and Lambda Web Functions.

- [![Six koi swimming among lily pads beneath red maple leaves](/projects/ftlc-web-animations-jig.webp) web animations jig](https://github.com/cottongeeks/playground/blob/main/ftlc-web-animations-jig/README.md)

  Heavily inspired by  [Meadow](https://meadow.page/) from Karan Ganesan, the jig turns animation written in C code into a single HTML file that plays offline. It uses [FTLC](https://github.com/rysana-os/ftlc) to compile the C code to WebAssembly.

- [![A red car on the coast, split between the color original and an Ilford HP5 Plus black-and-white print](/projects/filmroom.webp) Filmroom](https://github.com/cottongeeks/playground/blob/main/Filmroom/README.md)

  A browser darkroom with 25 film stocks, inspired by [Alasdair Monk’s tweet about Bloom](https://x.com/almonk/status/2138630433684250667). Filmroom recreates Bloom’s [Blood](https://blood-lang.org/) and [Metal](https://developer.apple.com/metal/) film simulation using WebGPU shaders, with a fallback written in Blood and compiled to WASM.

#### Dec 2026

- [![The Things I learned heading beside a branch of red blossoms](/projects/til.webp) Things I learned](https://til.cottongeeks.com/)

  A collection of mostly tech-related links and notes, ranging from interesting GitHub repos to color palettes, with an archive by date.

- [![A log cabin under the northern lights](/projects/snow-cottage.webp) Snow Cottage](https://github.com/cottongeeks/playground/blob/main/snow-cottage/README.md)

  An interactive WebGPU scene in one HTML file, inspired by [a tweet](https://x.com/TBurtonburger/status/2137655654869614611). Boots leave tracks in the snow and snowballs knock snow off the trees.

- [![A clay figure at a split keyboard in the glow of a desk lamp](/projects/claymation-programmer.webp) Claymation Programmer](https://github.com/cottongeeks/playground/blob/main/claymation-programmer/README.md)

  An eight-second stop-motion film about a programmer working late and a desk lamp that flickers to life. Rendered with [claymation](https://github.com/fournarin/claymation).

- [![A red car boxed in on a Rush Hour puzzle board](/projects/gridlock.webp) gridlock](https://github.com/cottongeeks/playground/blob/main/pl-demos/blood-gridlock/README.md)

  A Rush Hour solver that asks [Blood](https://blood-lang.org) to prove the red car can’t escape. The shortest counterexample is the shortest way out.

- [![Mountains and a setting sun dithered in four shades of green](/projects/dotmatrix.webp) dotmatrix](https://github.com/cottongeeks/playground/blob/main/pl-demos/zerolang-dotmatrix/README.md)

  A Game Boy Camera [filter](https://github.com/cottongeeks/playground/blob/main/pl-demos/README.md) for any photo. An agent typed all 1,082 bytes of WebAssembly as hex. [zerolang](https://zerolang.ai) checked its work.

- [![A tiny Santa, a wooden sled and folded paper trees against a snowy window](/projects/winter-diorama.webp) Winter Diorama](https://github.com/cottongeeks/playground/blob/main/winter-diorama/README.md)

  A [three.js](https://threejs.org) reconstruction of a windowsill decorated for Christmas. The camera circles the scene as snow falls outside.

Gist: [Hunk Notes to Markdown](https://gist.github.com/deepakjois/be7c7c1aef1d58d5523bd4f75702a84c) copies review notes to the clipboard as Markdown when [Hunk](https://hunk.dev) closes.

#### Nov 2026

- [![A short essay over a blurred desktop](/projects/zenread.webp) Zenread](https://github.com/cottongeeks/zenread/blob/main/README.md)

  A full-screen macOS reader built with Swift and AppKit. It displays plain text, Markdown or clipboard contents in a single column over a blurred desktop.

- [![A vector illustration of a sunny Berlin street with the TV tower in the distance](/projects/dictadraw.webp) Dictadraw](https://github.com/cottongeeks/dictadraw/blob/main/README.md)

  A coding agent writes TypeScript to turn a description into an editable SVG with [Paper.js](https://paperjs.org/). It inspects PNG previews rendered by [resvg](https://github.com/linebender/resvg) and revises the code.

Gist: [ytsum](https://gist.github.com/deepakjois/be7e796516e82c2ff38e3e2a427294e7) is a command-line tool that summarizes English YouTube transcripts via [OpenRouter](https://openrouter.ai). It uses Chrome cookies when available.

#### Oct 2026

- [![Two TV stills side by side in the meme editor](/projects/tv-show-memes.webp) TV Show Meme Generator](https://apps.debugjois.dev/tv-show-memes)

  A browser-based editor that arranges TV screenshots in a customizable grid and exports the result as a single JPEG.

#### Apr 2026

- [![The episode list with podcast names, titles and dates](/projects/transcript-reader.webp) Transcript Reader](https://apps.debugjois.dev/transcript-reader)

  A collection of podcast transcripts with speaker labels and links to the original episodes. A tool running on AWS transcribes the audio with [Deepgram](https://deepgram.com).
