import type { MouseEvent } from 'react';

interface BrandLogoProps {
  readonly onClick?: () => void;
}

export function BrandLogo({ onClick }: BrandLogoProps) {
  function handleClick(event: MouseEvent<HTMLAnchorElement>) {
    if (onClick) {
      event.preventDefault();
      onClick();
    }
  }

  return (
    <a
      href="/"
      className="brand-logo"
      aria-label="Centro Médico Aurora - Inicio"
      onClick={handleClick}
    >
      <svg
        className="brand-logo-svg"
        width="248"
        height="44"
        viewBox="0 0 280 52"
        fill="none"
        xmlns="http://www.w3.org/2000/svg"
        role="img"
        aria-hidden="true"
      >
        <defs>
          <clipPath id="aurora-cross-clip">
            <rect x="17" y="2" width="18" height="48" rx="4" />
            <rect x="2" y="17" width="48" height="18" rx="4" />
          </clipPath>
          <linearGradient id="aurora-warm" x1="2" y1="34" x2="36" y2="4" gradientUnits="userSpaceOnUse">
            <stop offset="0%" stopColor="#6B1F7C" />
            <stop offset="55%" stopColor="#F2A900" />
            <stop offset="100%" stopColor="#1B365D" />
          </linearGradient>
          <linearGradient id="aurora-cool" x1="16" y1="48" x2="50" y2="18" gradientUnits="userSpaceOnUse">
            <stop offset="0%" stopColor="#1B365D" />
            <stop offset="45%" stopColor="#00A396" />
            <stop offset="100%" stopColor="#6B1F7C" />
          </linearGradient>
        </defs>

        <g clipPath="url(#aurora-cross-clip)">
          <rect x="0" y="0" width="52" height="52" fill="#1B365D" />
          <path
            d="M-2 36 C16 36, 26 24, 34 -2 L42 6 C32 30, 18 42, -2 44 Z"
            fill="url(#aurora-warm)"
          />
          <path
            d="M12 54 C20 30, 32 18, 54 16 L54 28 C38 28, 28 38, 24 54 Z"
            fill="url(#aurora-cool)"
          />
          <path d="M-2 26 C12 26, 20 18, 24 0" stroke="#FFFFFF" strokeWidth="2.6" fill="none" />
          <path d="M0 37 C18 37, 29 25, 36 0" stroke="#FFFFFF" strokeWidth="2.6" fill="none" />
          <path d="M15 52 C21 31, 33 20, 52 18" stroke="#FFFFFF" strokeWidth="2.6" fill="none" />
          <path d="M27 52 C31 39, 39 31, 52 29" stroke="#FFFFFF" strokeWidth="2.4" fill="none" />
        </g>

        <text
          x="64"
          y="16"
          fill="#1B365D"
          fontFamily="'Plus Jakarta Sans', system-ui, sans-serif"
          fontSize="11.5"
          fontWeight="700"
          letterSpacing="1.4"
        >
          CENTRO MÉDICO
        </text>
        <text
          x="63"
          y="38"
          fill="#6B1F7C"
          fontFamily="'Plus Jakarta Sans', system-ui, sans-serif"
          fontSize="24.5"
          fontWeight="800"
          letterSpacing="0.5"
        >
          AURORA
        </text>
        <text
          x="64"
          y="49"
          fill="#64748B"
          fontFamily="'Plus Jakarta Sans', system-ui, sans-serif"
          fontSize="8.2"
          fontWeight="600"
          letterSpacing="1.2"
        >
          RED DE SALUD · AMBULATORIA
        </text>
      </svg>
    </a>
  );
}
