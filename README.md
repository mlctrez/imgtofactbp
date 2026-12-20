# imgtofactbp

[![Go Report Card](https://badge.mlctrez.com/mlctrez/imgtofactbp)](https://goreportcard.com/report/github.com/mlctrez/imgtofactbp)

A progressive web app that converts images to Factorio tile blueprints. It runs entirely in your browser via Go/WASM: load an image by clicking, dropping, or pasting it, and the app turns it into grayscale and then a thresholded black-and-white tile preview. It then builds a Factorio blueprint book with a sub-book for each selected tile type and a blueprint for each selected width, and copies the blueprint string to your clipboard.

### Demo

[https://mlctrez.github.io/imgtofactbp/](https://mlctrez.github.io/imgtofactbp/)

### Updates

The app works offline by caching itself through a service worker, so returning visitors may keep seeing an older version after a new one is deployed. When the browser detects the new version (for example on a later visit), a banner appears at the top of the page; click **Refresh** to load the latest build. A normal page reload also loads the latest build, including for users coming from the older light-mode version.

### Action screenshot

![Screenshot](web/screenshot.png)
