# openfluke.github.io

**Welvet is a Go AI engine.** **[Feature book](welvet/)** — why/what for every package with runnable Go examples.

Keywords for discovery: Go AI engine, Golang AI, Go machine learning, Golang neural network, OpenFluke Welvet.

```bash
python3 _gen_welvet_book.py --run          # HTML + examples + captured outputs
python3 _gen_welvet_book.py --run --pdf    # + PDF in dist/ (upload to GitHub Release)
./release-book.sh                          # release helper
cd welvet/examples/01-welvet && source ../env.sh && go run .
```

PDF is **not** committed — version **v1.8.2** from sibling `../welvet/README.md`, upload `dist/welvet-feature-book-v1.8.2.pdf` to [GitHub Releases](https://github.com/openfluke/openfluke.github.io/releases).

**[v1.8.2 Install](welvet/install.html)** — all OS × accelerators (front matter, before chapters). OpenCL §118–119; Windows amd64 OpenCL since **v1.8.2**. **v1.7.0** Apple MLX (`welvet.mlx`); **v1.6.x** Vulkan §103–109.
