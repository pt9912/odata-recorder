# homebrew-odata-recorder

Homebrew-Tap für `odata-recorder`, ein Recorder, Replay- und Mock-Server für OData-V4-Dienste.

Installation: `brew install pt9912/odata-recorder/odata-recorder`.

Wer den Tap zuerst einbindet und die Formel mit dem Kurznamen installiert, gibt ihn vorher frei; neuere Homebrew-Versionen lehnen sonst die Formel ab (`Refusing to load formula ... from untrusted tap`):

```sh
brew tap pt9912/odata-recorder
brew trust pt9912/odata-recorder
brew install odata-recorder
```

Der Tap trägt allein stabile Versionen, Linux und macOS je `amd64` und `arm64`; macOS ist nicht zugesagt und nicht geprüft. Die Datei `Formula/odata-recorder.rb` schreibt der Release-Lauf des Repos [`pt9912/odata-recorder`](https://github.com/pt9912/odata-recorder); sie wird nicht von Hand geändert.

Lizenz: MIT.
