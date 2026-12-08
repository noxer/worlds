# Step 11: decisions

This step was scheduled to run on its own, so these are the calls I made,
with the reason for each.

## 11.0: everything made by code

- **No recorded sounds.** A small synthesizer (package `synth`) makes all
  effects and music from numbers: oscillators (square, triangle, saw,
  sine, noise), envelopes and pitch slides.
  - It fits the project's rule of CC0 or self-made assets.
  - It adds almost nothing to the download.
  - It matches the chip-like pixel art.
  - The alternative was a pack of CC0 sounds, such as Kenney's audio
    packs. That would mean more realistic sounds but megabytes of
    downloads, and network access to fetch them.
- **Music is computed as it plays,** piece by piece, instead of rendering
  whole songs up front. A 20-second loop as 16-bit stereo is about 3.5 MB.
  Five of them, kept in memory in a browser tab, would be wasteful. A song
  is a little text, and the synthesis is cheap.
- **Songs are text patterns,** one token per step, like a tracker: notes
  (`C4`, `F#3`), `-` to hold, `.` for silence, `x` for drum hits.
  Accompaniment (bass, arpeggios) is built from chord lists by small
  helpers, and the melodies are written out.
- **Loops are seamless:** notes that ring past the end of the loop also
  sound at its start.
- **Tested without an audio device:**
  - reading the stream in different chunk sizes gives identical sound;
  - the second time round equals the first;
  - seeking works;
  - nothing is silent or clips.

## 11.1: sound effects

- **About 20 effects:**
  - steps (alternating feet), doors and warps, levers, crates, locks,
    chests, coins;
  - menu move, confirm and back, dialog pages, refusals;
  - in fights: hits, hard hits (6 damage or more), shoves, poison, stuns,
    healing and falls;
  - the cart's hooves while it rolls.
- **Jingles:** a victory fanfare, a sad fall for a defeat, and a short
  fanfare for quest news and levels gained.
- **How the game reaches sound:** the scene calls a small `Sounds`
  interface. Tests run silent, and `TestSounds` checks the calls with a
  recording stand-in. The same effect twice in one tick plays once, so a
  wide area hit isn't loud.
- **Walking into walls is silent.** Holding a direction against a wall
  would repeat the sound endlessly.

## 11.2: music

- **Five loops, each eight bars:**

  | Tune | Key and tempo | Character | Plays |
  |---|---|---|---|
  | village | C major, 108 BPM | light | in and round settlements, and in houses, inns and shops |
  | country | G major, 92 BPM | airy | out in the open, and on vehicles |
  | mine | A minor, 72 BPM | slow, with drips | in the mine, the cave and the old cellar (map property `music`) |
  | fight | D minor, 148 BPM | driving | in fights |
  | boss | E minor, 160 BPM | heavier | in fights with an enemy marked `boss: true` in the combat rules |

- **Changes between tunes** fade over a second. After a fight the victory
  or defeat jingle plays, then the place's tune comes back.
- **Sound in the menu** turns music and effects on or off together. It
  isn't saved yet; there's no settings storage apart from save slots. In
  the browser nothing plays before the first tap or key press: browsers
  require that, and Ebitengine handles it.
- **The browser check** hooked the page's audio output into an analyser:
  sound comes out, and the frame rate is unchanged. I can't judge by ear
  from here, so **the balance between music and effects, and the tunes
  themselves, are a first draft** for you to listen to. Volumes are
  numbers in `internal/sound/effects.go` and `music.go`.
