# NOMM publishing checklist (draft; not listed)

- Test the release with Nuclear Option and BepInEx 5 on an actual Windows PC: clean install, start the panel, enable audio, enter a single-player match, hear a live call, and verify only one exporter DLL is loaded.
- Test the ZIP layout using NOMM itself. The companion executable is launched by the player; merely installing the mod does not turn audio on.
- Make the matching source publicly accessible with the original exporter credits and MIT license intact. Do not include proprietary game assemblies.
- Use one GitHub Release, tag `v0.2.2`, with the complete ZIP as its release asset (not GitHub's automatic source archive).
- Mark the project AI-assisted in the NOMNOM submission. Record the **game version actually tested**, not an assumed version.
- Follow the registry's [submission schema and instructions](https://github.com/KopterBuzz/NOMNOM/blob/main/Docs/SCHEMA.md) and wait for maintainers' review. Do not claim listing until it lands in the registry.
