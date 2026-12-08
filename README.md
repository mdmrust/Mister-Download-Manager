# mister-download-manager

Multi-connection **HTTP** and **BitTorrent** transfer accelerator with native **Chrome, Firefox, and Edge** browser extensions, peer-column diagnostics, media capture hooks, and localization across **86 languages**.

<p align="center">
<img width="930" height="500" alt="images1" src="https://github.com/user-attachments/assets/f4296ff3-4bae-4ffc-afc9-74fe9941fdec" />

<img width="930" height="500" alt="images2" src="https://github.com/user-attachments/assets/5dc214f2-dbcd-4930-94ff-fac79142f4c6" />

## Transfer Segmentation & Browser Hooks

- **Segmented HTTP Engine:** Splits large files across parallel byte-range workers with automatic resume on connection drops.
- **BitTorrent Peer Inspector (`cmd/mdm-probe/main.go`)** — validates tracker reachability, segment count, and bandwidth caps.

```bash
go run ./cmd/mdm-probe --streams 16 --rate-mbps 250
```

<p align="center">
<img width="546" height="442" alt="images3" src="https://github.com/user-attachments/assets/22d74b71-e68d-4bd0-9d97-6fe262a44852" />

<img width="1120" height="630" alt="images4" src="https://github.com/user-attachments/assets/95d7bff1-74a5-4d05-a301-d4d0759d9232" />
