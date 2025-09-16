import React, { useEffect, useState } from "react";

interface LoadingIndicatorProps {
    loading?: boolean;
}

export default function PageLoadingIndicator({}: LoadingIndicatorProps) {
    const [progress, setProgress] = useState(0);

    useEffect(() => {
        let interval: any;

        const handlePageLoadStarted = () => {
            interval = setInterval(() => {
                setProgress((prevProgress) => {
                    if (prevProgress < 5) {
                        return prevProgress + 1;
                    }

                    if (prevProgress < 100) {
                        return prevProgress + 1 * (prevProgress / 100);
                    }
                    return 100;
                });
            }, 100);
        };

        const handlePageLoadEnded = () => {
            clearInterval(interval);
            setProgress(100);
            setTimeout(() => setProgress(0), 500);
        };

        document.addEventListener("pageload-started", handlePageLoadStarted);
        document.addEventListener("pageload-ended", handlePageLoadEnded);

        return () => {
            document.removeEventListener("pageload-started", handlePageLoadStarted);
            document.removeEventListener("pageload-ended", handlePageLoadEnded);
        };
    }, []);

    return (
        <div
            style={{
                position: "fixed",
                top: 0,
                left: 0,
                width: "100%",
                height: "3px",
                // backgroundColor: "#ffffff",
                zIndex: 999999999,
            }}
        >
            <div
                style={{
                    height: "100%",
                    width: `${progress}%`,
                    backgroundColor: "rgb(19, 17, 198)",
                    transition: "width 0.1s ease-out",
                }}
            ></div>
        </div>
    );
}