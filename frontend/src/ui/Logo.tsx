/** Three bars of a meter, and one bit that jumps. */
export function Logo({ size }: { size: number }) {
  return (
    <svg className="logo" width={size} height={size} viewBox="0 0 24 24" aria-hidden>
      <g className="logo-stays">
        <rect x="2" y="12" width="5.6" height="10" rx="2.3" />
        <rect x="9.2" y="6" width="5.6" height="16" rx="2.3" />
        <rect x="16.4" y="10.4" width="5.6" height="11.6" rx="2.3" />
      </g>
      <rect className="logo-goes" x="16.4" y="2" width="5.6" height="5.6" rx="2" />
    </svg>
  )
}
