import { cn } from '@/lib/utils';

interface LogoProps extends React.SVGProps<SVGSVGElement> {
    className?: string;
}

const RING_COLOUR = 'var(--logo-ring, currentColor)';
const PULSE_COLOUR = 'var(--logo-pulse, #fbbf24)';
const SWEEP = 'M68.2 16.2 A48 48 0 0 1 104.7 38.6';

function Logo({ className, ...props }: LogoProps) {
    return (
        <svg
            aria-label="CrawlAGI"
            className={cn(className)}
            role="img"
            viewBox="0 0 128 128"
            xmlns="http://www.w3.org/2000/svg"
            {...props}
        >
            <circle
                cx="64"
                cy="64"
                fill="none"
                r="39"
                stroke={RING_COLOUR}
                strokeWidth="8"
            />
            <g fill={RING_COLOUR}>
                <circle
                    cx="103"
                    cy="64"
                    r="8"
                />
                <circle
                    cx="44.5"
                    cy="97.8"
                    r="8"
                />
                <circle
                    cx="44.5"
                    cy="30.2"
                    r="8"
                />
            </g>
            <path
                d={SWEEP}
                fill="none"
                stroke={PULSE_COLOUR}
                strokeLinecap="round"
                strokeWidth="6"
            />
            <circle
                cx="104.7"
                cy="38.6"
                fill={PULSE_COLOUR}
                r="7.5"
            />
        </svg>
    );
}

export default Logo;
