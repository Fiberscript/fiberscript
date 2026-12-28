# Fiberscript
A Javascript like new web language but compiled. Fiberscript's UI renders in a new rendering engine. No HTML and CSS file need for building UIs. 


## UI Syntax Preview

> **Note:** This example does not work yet. FiberScript is still in
> development, and this only shows how the UI syntax is planned to look.

```
import fiber/page

// Build the UI
fn render() {
    // The root of the page
    page.Main(
        // A text component with a text color
        page.Text("Hello FiberScript").Color("#121212")
    ).Width(720).Height(370).BgColor("#ffffdb") // size in px, colors in hex
}

render()
```
