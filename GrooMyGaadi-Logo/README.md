# GrooMyGaadi • At My Gate

The small AMG plate stands for At My Gate.

Use the full logo at about **232 × 48 CSS pixels** in the website header. Keep its aspect ratio and the clear space above the lettering so the moving star stays visible.

| Files | Use |
| --- | --- |
| GrooMyGaadi-AMG-Dark.gif | Animated logo on the dark header color #0E0F11 |
| GrooMyGaadi-AMG-Light.gif | Animated logo on the light header color #F5F3EE |
| Gigi-Wink.gif | Standalone 360 × 360 transparent mascot |
| GrooMyGaadi-AMG-Dark.webp and GrooMyGaadi-AMG-Light.webp | Animated logos with transparent backgrounds for either theme |
| GrooMyGaadi-AMG-Dark.png and GrooMyGaadi-AMG-Light.png | Transparent stills for reduced motion |
| GrooMyGaadi-AMG-Dark.svg and GrooMyGaadi-AMG-Light.svg | Scalable, transparent stills with all letters outlined |

All GIFs repeat every 5.17 seconds. The logo holds still for a moment before the next jump. The full wordmark GIFs are 924 × 192 pixels. The PNG and WebP files are 616 × 128 pixels. Use the mascot alone at 40 to 48 pixels in compact navigation.

## Use in your header

Copy the images to the public /brand/ folder. Use the following example when the header follows the system theme. It loads a still for visitors who prefer reduced motion.

```html
<picture>
  <source media="(prefers-reduced-motion: reduce) and (prefers-color-scheme: dark)"
          srcset="/brand/GrooMyGaadi-AMG-Dark.png">
  <source media="(prefers-reduced-motion: reduce)"
          srcset="/brand/GrooMyGaadi-AMG-Light.png">
  <source media="(prefers-color-scheme: dark)"
          srcset="/brand/GrooMyGaadi-AMG-Dark.gif">
  <img src="/brand/GrooMyGaadi-AMG-Light.gif" alt="GrooMyGaadi AMG"
       width="924" height="192" style="display:block;width:232px;max-width:100%;height:auto">
</picture>
```

For a manual theme switch, select Dark or Light from the active header theme. Keep the reduced-motion condition. This React example uses your existing resolved theme value.

```jsx
function GigiLogo({ resolvedTheme }) {
  const name = resolvedTheme === "dark" ? "Dark" : "Light";
  const base = "/brand/GrooMyGaadi-AMG-" + name;
  return (
    <picture>
      <source media="(prefers-reduced-motion: reduce)" srcSet={base + ".png"} />
      <img src={base + ".gif"} alt="GrooMyGaadi AMG" width={924} height={192}
        style={{ display: "block", width: 232, maxWidth: "100%", height: "auto" }} />
    </picture>
  );
}
```

If the navigation background changes as the page scrolls, swap the .gif extension for .webp to keep the background transparent.
