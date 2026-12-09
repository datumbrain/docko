<script lang="ts">
  // The docko mark: three stacked containers. Always in Catppuccin Latte
  // colours (peach on top, text below) on a Latte base tile, like the app
  // icon, so it reads the same in light and dark mode.
  // Source: build/logo/docko-mark.svg.
  let { size = 26 }: { size?: number } = $props()
</script>

<svg width={size} height={size} viewBox="0 0 64 64" role="img" aria-label="docko">
  <rect x="0" y="0" width="64" height="64" rx="15" fill="#eff1f5" />
  <g transform="translate(32 32) scale(.78) translate(-32 -31)">
    <rect x="19" y="9" width="26" height="19" rx="4" fill="#fe640b" />
    <rect x="4" y="34" width="26" height="19" rx="4" fill="#4c4f69" />
    <rect x="34" y="34" width="26" height="19" rx="4" fill="#4c4f69" />
  </g>
</svg>
