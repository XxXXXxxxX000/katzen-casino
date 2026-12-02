# Katzen-Casino 🐱👍

Ein kleines Glücksspiel für Windows: Chance einstellen, Zahl wählen, drehen.
Wer verliert, kriegt eine Strafe. Wer gewinnt, kriegt die Daumen-hoch-Katze.

## Download

Die fertige `.exe` gibt es unter **[Releases](../../releases/latest)** → `KatzenCasino.zip` herunterladen, entpacken, `KatzenCasino.exe` starten.
Keine Installation nötig (Windows 10/11, 64 Bit).

> Windows zeigt beim ersten Start evtl. „Der Computer wurde durch Windows geschützt“, weil die Datei nicht signiert ist.
> Dann auf **Weitere Informationen → Trotzdem ausführen** klicken.

## So geht's

1. **Chance** einstellen, z. B. `1 zu 6` (2 bis 1000).
2. **Deine Zahl** eingeben (1 bis N).
3. **Modus** wählen:
   - **Roulette** – trifft die gezogene Zahl deine Zahl → Strafe, sonst Katze.
   - **Raten** – rätst du falsch → Strafe, rätst du richtig → Katze.
4. **Drehen!** (oder Enter).

**Strafen** (zufällig aus den angehakten):

- 🔇 Ton stumm schalten
- 🔊 Lautstärke auf 100 %
- 🗕 Alle Fenster minimieren (das Spiel kommt nach 1,5 s von selbst zurück)
- 🖱️ Maus wegteleportieren (springt ein paar Mal wild herum und bleibt irgendwo stehen)
- 📺 Video abspielen (öffnet ein Video im Browser und dreht auf 100 % auf)
- 👻 Jumpscare (ein Bild erscheint kurz bildschirmfüllend mit Schreck-Ton; verschwindet von selbst oder per Klick/Taste)

Mit **Aktive Strafen verbergen** siehst du vorher nicht, welche Strafe kommt – nur „Überraschung“.

Mit **CHAOS-Modus** geht bei jeder Niederlage alles Angehakte gleichzeitig los – plus wackelndes, blinkendes Fenster und Buzzer. Je länger die Pech-Strähne, desto wilder. Ein Gewinn setzt sie zurück. Das Spielfenster lässt sich dabei jederzeit normal schließen.

**Gewonnen:** Die Katze erscheint, nach 3 Sekunden oder einem Klick beginnt eine neue Runde.

## Selbst bauen

Braucht nur [Go](https://go.dev) (1.24+), läuft auch unter Linux/macOS:

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w -X main.version=v$(cat VERSION)" -o KatzenCasino.exe .
```

Icon, Manifest und Versionsinfo stecken in `rsrc_windows_amd64.syso` (erzeugt aus `app.rc`).

## Neue Version veröffentlichen

1. Nummer in `VERSION` erhöhen (z. B. `1.2.0`) und in der README unter **Versionen** eine Zeile `- **v1.2.0** – …` ergänzen.
2. Auf `main` pushen.

GitHub Actions baut dann die `.exe`, erstellt das Tag `v1.2.0` und ein Release mit `KatzenCasino.zip`.
Pushes ohne neue Versionsnummer bauen nur (Download unter *Actions → Artefakte*), ohne Release.

## Versionen

- **v1.3.0** – CHAOS-Modus (alle Strafen gleichzeitig, eskaliert mit der Pech-Strähne) und Jumpscare-Strafe mit eigenem Bild.
- **v1.2.0** – neue Video-Strafe (Browser + 100 % Lautstärke) und Überraschungsmodus zum Verbergen der aktiven Strafen.
- **v1.1.0** – neue Strafe: Maus wird wegteleportiert (auch über mehrere Monitore).
- **v1.0.0** – erste Version: Roulette- und Raten-Modus, drei Strafen, Katzen-Popup, Versionsnummer im Fenstertitel.
