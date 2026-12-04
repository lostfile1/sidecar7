
---

### 4. `AVATARS.md` (How to Make Your Own Avatar)

```markdown
# Creating Custom Avatars for Sidecar7

Sidecar7 keeps all avatar assets 100% client-side. It searches for avatars in `./avatars/` (next to the `sidecar7` binary or current working directory) and also supports dragging and dropping files or folders directly onto the Sidecar7 window.

You can create **three types** of avatars:
1. **3D Models (`.glb`, `.gltf`, `.obj`)**
2. **2D Multi-State / Animated Sprite Folders**
3. **Single-Image 2D Avatars (`.png`, `.jpg`, `.jpeg`, `.webp`, `.bmp`)**

---

## Option 1: 3D Model Avatars (`.glb`, `.gltf`, `.obj`)

Sidecar7 renders 3D avatars inside a perspective camera (`Fovy: 42°`) with automatic bounding-box centering and scaling (`1.45 / max_extent`), plus subtle wireframe overlay and expression tinting.

### Exporting from Blender
1. **Orientation & Origin:** Face your character toward **`+Z`** with **`+Y` up**, centered near the world origin `(0, 0, 0)`.
2. **Polycount & Materials:** Low-poly retro meshes (500–5,000 triangles) with vertex colors or packed base-color textures look best in the `300×390` stage and `64×64` mini-dock.
3. **Animations (Optional):**
   * If you export a `.glb` / `.gltf` with skeletal or object animation tracks, Sidecar7 loads them automatically (`clip_0`, `clip_1`, ...) and plays them at 24 FPS.
   * Use `/anim list`, `/anim next`, or `/anim clip_0` to inspect or lock specific clips.
4. **Export Settings (`File -> Export -> glTF 2.0 (.glb)`):**
   * Format: **glTF Binary (`.glb`)**
   * Include: Selected Objects (Mesh + Armature)
   * Transform: `+Y Up` enabled
   * Geometry: Apply Modifiers, UVs, Normals, Vertex Colors
   * Animation: Enabled (if animated)
5. **Install:** Drop `mybot.glb` into `./avatars/mybot.glb` and run `/avatar mybot.glb` (or drag it straight onto the Sidecar7 window).

---

## Option 2: 2D Animated & Expression Sprite Folders

For a classic desktop mascot or 1990s/Y2K pixel-art companion, create a subfolder inside `./avatars/` (for example `./avatars/katbot/`).

### Supported Filenames
Sidecar7 maps filenames (case-insensitive) to character states and expressions:

| Filename Pattern | When It Plays |
|---|---|
| `neutral.png` (or `idle.png`) | Default resting state |
| `happy.png` | Happy responses, clean builds, positive triggers |
| `angry.png` | Errors, offline servers, thermal alerts, failed checks |
| `surprised.png` | LLM thinking, incoming alerts, discoveries |
| `walk.png` | Roaming horizontally across the desktop (`/wander`) |
| `talk.png` | Active speech bubble display |
| `sleep.png` | Idle sleep mode (`Zzz...` after 5 minutes) |

### Multi-Frame Animations (`_0`, `_1`, `_2`, ...)
Any state can be animated at **8 FPS** by numbering frames with `_0`, `_1`, `_2`, etc. (or `-0`, `-1`, `-2`):

```text
avatars/katbot/
├── idle_0.png
├── idle_1.png
├── idle_2.png
├── walk_0.png
├── walk_1.png
├── walk_2.png
├── walk_3.png
├── talk_0.png
├── talk_1.png
├── happy.png
├── angry.png
├── surprised.png
└── sleep.png
