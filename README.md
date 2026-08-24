# <img src="icon/icon.png" alt="PIC icon" width="44" height="44" style="vertical-align: middle;" /> PIC – Picture Image Converter 

**PIC** is a simple offline image converter that lets you resize and compress images with full control over quality and dimensions – no ads, no internet, no limits. Available in 6 languages.

Whether you're a solo developer needing to standardise image sizes, or anyone who wants to control file weight without paying for subscriptions – PIC gives you a fast, offline tool to get the job done.

---

## Performance Notes

### Processing Speed & OS Differences

PIC handles lightweight images (up to a few MB) **instantly** – under a second on both Windows and Linux.  
For larger files (20–50 MB), speed depends on your hardware (CPU, RAM, disk) and OS:

- **Linux** – processing may take **several minutes**, but is generally faster due to more efficient system calls, native CGO linking, and better filesystem performance.
- **Windows** – can take **tens of minutes**, especially on older hardware or HDDs.

**Why Linux is faster (but not magic):**  
Linux system calls (ext4) and native linking are more direct; Go's scheduler also has slightly lower latency. Windows uses MinGW‑w64 with an extra emulation layer, which adds overhead.

> **Tip:** If you regularly work with large images on Windows, try running PIC under **WSL (Windows Subsystem for Linux)** – you'll get Linux performance while staying on Windows.

---

## Features

### What You See (User‑Friendly Controls)

- Compress images to a **specific target file size** (in MB).
- Set a **minimum quality** threshold (0–100) and **step size** for JPEG compression.
- Resize images with **custom maximum width and height** (aspect ratio preserved).
- Supports **JPEG, PNG, GIF, BMP, TIFF, WebP** as input and exports to **JPEG** (with quality control) or **PNG** (lossless).
- **Localised** into 6 languages: English, Russian, French, Spanish, Chinese, and Arabic.
- Remembers the chosen language between launches.
- **Self‑contained Windows executable** – no external DLLs required.

### Under the Hood (Advanced & Tuning)

- **Binary search** for JPEG quality: the algorithm automatically finds the highest quality that keeps the file size within your target, using the specified minimum quality and step.
- **Catmull‑Rom bicubic interpolation** for resizing – preserves sharpness and fine details better than simpler methods.
- **Reusable RGBA buffer**: during image resizing, memory allocation is minimised by reusing a single buffer for images of the same size. If the next image has the same dimensions, the existing buffer is reused – if not, a new one is allocated and the old one is discarded. This reduces GC pressure and improves performance. The buffer is automatically freed if it exceeds 50 MB (see `resize.go`).
- **Built‑in profiling** (commented out by default): you can enable `printProcessInfo()` and `startProfiling()` in `internal/app/app.go` to monitor:
  - Process PID (handy for debugging)
  - Memory usage (heap, system memory)
  - CPU utilisation
  - Number of goroutines
- **GC tuning**: the line `debug.SetGCPercent(25)` adjusts garbage collection frequency.  
  - Lower values (e.g., 25) reduce memory usage at the cost of slightly higher CPU load.  
  - Higher values (e.g., 100) favour CPU efficiency but may use more RAM.  
  You can change this value to match your hardware priorities – more RAM? lower GC. Stronger CPU? higher GC.


> **For developers and power users**: PIC is designed to be transparent and adaptable – you can easily tweak it to better fit your specific workflow or hardware environment. All key parameters and internal logic are clearly exposed in the source code, so you can modify behaviour, experiment with different settings, or even extend functionality. And if something doesn't work as expected, you can always revert to the original version – the code is simple, local, and fully under your control.

---

## Project structure

```
picture_image_converter/
├── .vscode/
│   └── settings.json
│
├── build/
│   └── picture_image_converter/
│       ├── pic_v1.0.3.bin
│       ├── pic_v1.0.3.exe
│       ├── pic_linux_v1.0.3.bin
│       └── language.json
│ 
├── result_build/
│   ├── pic_v1.0.3.bin
│   ├── pic_v1.0.3.exe
│   ├── pic_linux_v1.0.3.bin
│   ├── glfw3.dll
│   └── language.json
│
├── cmd/
│   └── picture_image_converter/
│       └── main.go
│
├── icon/
│   ├── app.rc
│   ├── icon.ico
│   └── icon.png
│
├── internal/
│   ├── app/
│   │   ├── app.go
│   │   └── icon.png
│   ├── config/
│   │   └── config.go
│   ├── core/
│   │   ├── image.go
│   │   └── interfaces.go
│   ├── repository/
│   │   └── repository.go
│   ├── services/
│   │   └── image_converter/
│   │       ├── converter.go
│   │       ├── decoder.go
│   │       ├── encoder.go
│   │       ├── resize.go
│   │       └── resulting_types.go
│   └── utils/
│       └── errors/
│           ├── errors.go
│           └── errors_list.go
│
├── ui/
│   ├── localization/
│   │   ├── language_manager.go
│   │   ├── en.json
│   │   ├── ru.json
│   │   ├── fr.json
│   │   ├── es.json
│   │   ├── zh.json
│   │   └── ar.json
│   ├── presenters/
│   │   └── main_presenter.go
│   └── screens/
│       └── main_screen.go
│
├── go.mod
├── go.sum
├── Makefile
├── LICENSE
└── README.md
```

> **Note:** The `.vscode/settings.json` file sets environment variables for the Go language server and other VS Code tools. It ensures `CGO_ENABLED`, `CGO_CFLAGS`, and `CGO_LDFLAGS` are correctly configured when editing the code, preventing false "cannot find glfw3" errors. The paths point to the TDM-GCC installation used for Windows builds.

---

## Build and Usage

PIC comes with **pre‑built executables** located in the `result_build/` folder. These are copies of the binaries from `build/picture_image_converter/` and are preserved even if you run `make clean` (which deletes the `build/` directory). This allows you to experiment with the source code and rebuild the application while keeping a working version ready to use.

If you prefer, you can also compile the application yourself using the instructions below.

### Building for Your Current OS (Linux)

The simplest way to build PIC on your local machine is to use the provided Makefile. It automatically detects your operating system and architecture.

```bash
make build
```

This will compile the binary and place it in build/picture_image_converter/pic_v1.0.3.bin.

To run the application, use:

```bash
make run
```

Alternatively, you can run the binary directly:

```bash
./build/picture_image_converter/pic_v1.0.3.bin
```

You can also double‑click the binary file (pic_v1.0.3.bin) in your file manager to launch the application, or copy it to any convenient folder and run it from there – no installation required.

### Building for Linux (64‑bit)

If you are on a different platform but want to build a Linux executable, use:

```bash
make linux
```

This will produce a binary named pic_linux_v1.0.3.bin inside build/picture_image_converter/.

You can run it the same way as the locally built binary – using any of the methods mentioned above. No additional installation is required.

### Building for Windows (64‑bit or 32‑bit)

PIC can be compiled into a self‑contained Windows executable that does not require any external DLLs.  
Follow these steps carefully. The instructions assume a **64‑bit** system; for **32‑bit**, adjust the file names and paths accordingly.

1. Install TDM-GCC

- Go to the official TDM‑GCC download page:  
  [https://jmeubank.github.io/tdm-gcc/](https://jmeubank.github.io/tdm-gcc/)
- On the page, locate the **“TDM‑GCC 10.3.0 release”** section and download the appropriate installer:
  - For **64‑bit Windows** → choose **`tdm64-gcc-10.3.0-2.exe`** (this is the full offline installer for MinGW‑w64, supporting both 64‑bit and 32‑bit compilation).
  - For **32‑bit Windows** → choose **`tdm-gcc-10.3.0.exe`** (the classic MinGW.org edition, 32‑bit only).  
    *Note: The 64‑bit installer is recommended even if you plan to build 32‑bit binaries, because it can target both architectures. The instructions below use the 64‑bit edition; adjust paths if you use the 32‑bit one.*
- Run the downloaded installer.
- **On the first launch**, the installer will ask whether you want to *Create* a new configuration or *Modify* an existing one. Since this is a fresh installation, click **“CREATE”**.
- In the following screens, accept the **recommended system settings** (default components are sufficient for building PIC).
- **Crucial:** when you reach the “Select Additional Tasks” page, **make sure the checkbox “Add to PATH” is ticked**. This adds the compiler binaries to your system `PATH`, so that Go’s CGO toolchain can find them.
- Complete the installation. By default, TDM‑GCC is installed to `C:\TDM-GCC-64` (for the 64‑bit edition) or `C:\TDM-GCC` (for the 32‑bit one). The rest of this guide uses the 64‑bit path; adjust if you installed the 32‑bit version.

2. Download GLFW (pre‑compiled for MinGW)

- Visit the official GLFW download page:  
  [https://www.glfw.org/download.html](https://www.glfw.org/download.html)
- Under “Windows pre‑compiled binaries”, choose the package that matches your system:
  - **64‑bit Windows** → download **`glfw-3.5.1.bin.WIN64.zip`**
  - **32‑bit Windows** → download **`glfw-3.5.1.bin.WIN32.zip`**
- Extract the archive to a convenient location, for example:
  - 64‑bit: `C:\glfw\glfw-3.5.1.bin.WIN64`
  - 32‑bit: `C:\glfw\glfw-3.5.1.bin.WIN32`

> **Tip:** You can choose any folder, but the examples below assume the above paths. If you use a different location, update the paths in the subsequent commands accordingly.

3. Copy GLFW headers and libraries into TDM-GCC

Open **PowerShell** (as Administrator, if needed) and run the following commands.

**For 64‑bit Windows** (adjust the source folder if you extracted elsewhere):

```powershell
Copy-Item -Recurse "C:\glfw\glfw-3.5.1.bin.WIN64\include\GLFW" "C:\TDM-GCC-64\include\"
Copy-Item "C:\glfw\glfw-3.5.1.bin.WIN64\lib-mingw-w64\libglfw3.a" "C:\TDM-GCC-64\lib\"
```

**For 32‑bit Windows** (adjust the source folder and the destination – the 32‑bit TDM‑GCC typically installs to C:\TDM-GCC):

```powershell
Copy-Item -Recurse "C:\glfw\glfw-3.5.1.bin.WIN32\include\GLFW" "C:\TDM-GCC\include\"
Copy-Item "C:\glfw\glfw-3.5.1.bin.WIN32\lib-mingw-w64\libglfw3.a" "C:\TDM-GCC\lib\"
```

> **Note:** We use static linking – only libglfw3.a is needed. For more details, see the Static Linking entry in the Glossary.

4. Set environment variables and build with static linking

First, set the required environment variables for CGO and the target architecture. Then, embed a custom icon into the executable – the project includes `icon/app.rc` (a resource script) and `icon/icon.ico` (the actual icon file). The `windres` tool (from TDM‑GCC) generates a temporary resource object file `app.syso` and places it next to `main.go`. The Go compiler automatically links this file into the final `.exe`. After the build, the temporary file is removed – it is no longer needed.

From the project root directory, open **PowerShell** and run the following commands.

**For 64‑bit Windows**:

```powershell
$env:CGO_ENABLED=1
$env:GOARCH="amd64"
$env:GOOS="windows"
$env:CGO_CFLAGS="-IC:/TDM-GCC-64/include -m64"
$env:CGO_LDFLAGS="-LC:/TDM-GCC-64/lib -lglfw3 -lgdi32 -lopengl32 -luser32 -lkernel32 -lwinmm -static -static-libgcc -static-libstdc++ -m64 -Wl,--subsystem,windows"
windres -i icon/app.rc -o cmd/picture_image_converter/app.syso
go build -v -ldflags="-s -w" -o build/picture_image_converter/pic_v1.0.3.exe ./cmd/picture_image_converter
del cmd\picture_image_converter\app.syso
```

**For 32‑bit Windows** (adjust paths and architecture flags):

```powershell
$env:CGO_ENABLED=1
$env:GOARCH="386"
$env:GOOS="windows"
$env:CGO_CFLAGS="-IC:/TDM-GCC/include -m32"
$env:CGO_LDFLAGS="-LC:/TDM-GCC/lib -lglfw3 -lgdi32 -lopengl32 -luser32 -lkernel32 -lwinmm -static -static-libgcc -static-libstdc++ -m32 -Wl,--subsystem,windows"
windres -i icon/app.rc -o cmd/picture_image_converter/app.syso
go build -v -ldflags="-s -w" -o build/picture_image_converter/pic_v1.0.3.exe ./cmd/picture_image_converter
del cmd\picture_image_converter\app.syso
```

> **Important:** If you installed TDM‑GCC to a different folder, update the -I and -L paths accordingly.
The flags -static -static-libgcc -static-libstdc++ ensure that all C runtime and C++ libraries are embedded into the final .exe.

5. Run the executable

```powershell
.\build\picture_image_converter\pic_v1.0.3.exe
```

> **Note:** The resulting pic_v1.0.3.exe is statically linked – all libraries are embedded, so no external .dll files are required. See the Static Linking entry in the Glossary for a detailed explanation.

**First compilation may take a while** – especially if your project is on an older hard drive or your internet connection is unstable. The very ***first build typically*** completes within ***5–15 minutes***, but it can occasionally take longer. Subsequent compilations will be noticeably faster because Go caches compiled packages and dependencies.

You can also double‑click pic_v1.0.3.exe in File Explorer, or move it to any folder and launch it from there – the executable is fully portable.

⚠️ Important Note About fyne-cross
This project requires Go 1.25.0 or later.
If you attempt to build using fyne-cross (especially with Docker), you may encounter compatibility issues because fyne-cross often uses an older Go version (e.g., 1.24.x) by default. This can lead to compilation failures or missing features.

We recommend using the local build process described above – it is tested, reliable, and produces a fully static Windows executable without external dependencies.

### macOS Support
The authors do not own MacBooks and cannot test, compile, or run the application on macOS.
We cannot guarantee that the instructions provided here will work on macOS, and we do not offer support for that platform at this time.
Contributions and pull requests for macOS compatibility are welcome!

---

## Glossary of Key Terms

This section explains the main concepts, algorithms, and technical terms used throughout the project – useful for both beginners and experienced developers.


### `Binary Search` (JPEG Quality Optimisation)
The algorithm finds the highest possible JPEG quality that keeps the file size within the user‑defined target.
Instead of trying every quality value, it uses binary search – it repeatedly splits the quality range (e.g., from 0 to 100) in half and tests the middle value. If the resulting file is too large, it searches the lower half; if it fits, it searches the upper half.
This quickly converges on the optimal quality, minimising compression time while maximising image quality.

**Where to find it in code:**
`internal/services/image_converter/converter.go` – inside the `Convert()` method.


### `Catmull‑Rom Bicubic Interpolation` (Resizing)

When resizing an image, each output pixel is calculated from surrounding original pixels. **Catmull‑Rom** is a **cubic spline** – a smooth mathematical curve that passes through given points. In image processing, it is applied **bi‑directionally** (horizontally and vertically) to create a **bicubic interpolation** kernel.

This method uses **16 surrounding pixels** (a 4×4 grid) to compute each new pixel, producing **sharper, more detailed results** than simpler bilinear interpolation (which only uses 4 pixels). Catmull‑Rom‑based bicubic interpolation strikes an excellent balance between preserving edges and reducing blur.

**Where to find it in code:**
`internal/services/image_converter/resize.go` – `resizeImage()` uses `draw.CatmullRom.Scale()`.


### `Reusable RGBA Buffer` (Memory Optimisation)

To avoid allocating a new image buffer every time an image is resized, PIC uses a **reusable RGBA buffer**.  
`getReusableRGBA()` checks if an existing buffer already has the exact requested size. If yes, it reuses it; otherwise, it discards the old buffer and allocates a new one.  
This reduces memory churn and improves performance, especially when processing multiple images in a row. The buffer is automatically freed if it exceeds 50 MB to prevent memory bloat.

**Where to find it in code:**  
`internal/services/image_converter/resize.go` – `getReusableRGBA()` and `ReleaseBuffer()` functions.


### `Garbage Collector (GC) Tuning`

Go's garbage collector automatically frees unused memory. The line `debug.SetGCPercent(25)` in `app.go` tells the GC to run more aggressively (default is 100).  
- **Lower values (e.g., 25)** → less memory usage, but slightly higher CPU load (more frequent GC cycles).  
- **Higher values (e.g., 100)** → more RAM, but lower CPU load (less frequent GC).  

You can change this value to match your hardware – if you have plenty of RAM, increase it; if RAM is limited, keep it low.

**Where to find it in code:**  
`internal/app/app.go` – inside the `Start()` function.


### `Static Linking` (Self‑Contained Windows Executable)

When building with `-static -static-libgcc -static-libstdc++`, all dependencies (GLFW, GCC runtime, C++ libraries) are embedded directly into `pic_v1.0.3.exe`. The resulting binary **requires no external `.dll` files** – it runs on any Windows system out‑of‑the‑box.

**Why static linking?**  
- **Portability** – copy `pic_v1.0.3.exe` anywhere, double‑click, and it works – no installation or extra files needed.  
- **No dependency hassle** – users don't need to manage DLLs; distribution is a single, self-contained file.  
- **Consistency** – the application behaves identically on every machine, since all dependencies are fixed inside the binary.

**Trade‑off:** The file is larger – about **~25 MB** (including the entire Go application, all logic, and embedded libraries). This is a small price for a fully portable utility that works without any external runtime.

**Where to find the flags:**  
They are part of `CGO_LDFLAGS` in the Windows build instructions.


### What Is `glfw3.dll`?

`glfw3.dll` is a dynamic library used by GLFW (a library for window creation and OpenGL handling).  
- **Static linking** (our default) → `glfw3.dll` is **not needed** – everything is compiled into `pic_v1.0.3.exe`.  
- **Dynamic linking** → `glfw3.dll` must be placed in the same folder as `pic_v1.0.3.exe` at runtime.

We recommend static linking because it makes distribution and usage much simpler.


### What Is `TDM-GCC`?

TDM-GCC is a **ready‑to‑use GCC compiler for Windows**. It includes:
- MinGW‑w64 (tools to compile C/C++ under Windows)
- All necessary headers and libraries
- A simple installer that automatically adds itself to the system `PATH`

It is the recommended compiler for building PIC on Windows because it avoids the manual hassle of setting up MinGW.


### What Is `GLFW`?

GLFW is an **open‑source, multi‑platform library** for creating windows, handling input (keyboard, mouse, joystick), and managing OpenGL contexts.  
It provides a simple, consistent API for window management and event handling, which makes it ideal for applications that need a graphical user interface or real‑time rendering.

In this project, GLFW is used **indirectly** via the [Fyne](https://fyne.io/) toolkit – Fyne relies on GLFW as its underlying driver for desktop platforms (Windows, Linux, macOS) to create windows and process user input.  
Because PIC uses Fyne for its UI, GLFW must be available during the build process.

**Key facts about GLFW in PIC:**

- **Static linking** – we embed GLFW directly into `pic_v1.0.3.exe` so no external `glfw3.dll` is needed.
- **Pre‑compiled binaries** – we download the official Windows package from [glfw.org](https://www.glfw.org/) and copy the headers and static library into TDM‑GCC.
- **CGO dependency** – GLFW is written in C, so Go needs CGO and a C compiler (TDM‑GCC) to link it.

**Where to find it in the build process:**  
The steps for downloading and copying GLFW are described in the **"Building for Windows"** section – items 2 and 3.


### Why Not `fyne-cross`?

`fyne-cross` is a tool that uses Docker to cross‑compile Fyne applications. However, PIC requires **Go 1.25.0** or later, while `fyne-cross` often defaults to older Go versions (e.g., 1.24.x).  
This version mismatch can cause compilation errors or missing features.  

We recommend using the **local build process** described in the Windows section – it is tested, reliable, and gives you full control.

---

## License

© 2026 CombiningIdeas (PIC – Picture Image Converter). All rights reserved.  
This project is licensed under the **GNU Affero General Public License v3.0 (AGPL-3.0)**.  
For full license text, see the [LICENSE](LICENSE) file.  
Project source code: [https://github.com/CombiningIdeas/picture-image-converter](https://github.com/CombiningIdeas/picture-image-converter)