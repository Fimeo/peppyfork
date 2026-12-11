import { InteractiveDemo } from '@rustrak/openshowcase-player-react';

import type { Demo } from '@/lib/help';

export default function DemoPlayer({ demo }: { demo: Demo }) {
    return (
        <div className={demo.phone ? 'mx-auto w-full max-w-[min(22rem,calc((92dvh-11rem)*390/844))]' : 'w-full'}>
            <InteractiveDemo
                src={demo.src}
                aspectRatio={demo.phone ? 390 / 844 : 1280 / 800}
                wrapper={demo.phone ? 'bezel' : 'browser'}
                backdrop={null}
                hotspotStyle={{ bgColor: '#d8ff3e', textColor: '#0b0b0c' }}
            />
        </div>
    );
}
