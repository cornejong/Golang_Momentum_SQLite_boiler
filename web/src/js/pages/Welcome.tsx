import React, { CSSProperties, useEffect, useState } from "react";

export default function Welcome() {
    const [isLoaded, setIsLoaded] = useState(false);

    useEffect(() => {
        setIsLoaded(true);
    }, []);

    return (
        <div style={styles.container}>
            <div style={styles.background}>
                <div style={styles.gradientOrb1}></div>
                <div style={styles.gradientOrb2}></div>
                <div style={styles.gradientOrb3}></div>
            </div>
            
            <div style={{
                ...styles.content,
                opacity: isLoaded ? 1 : 0,
                transform: isLoaded ? 'translateY(0)' : 'translateY(20px)',
                transition: 'all 0.8s cubic-bezier(0.4, 0, 0.2, 1)',
            }}>
                <div style={styles.logoContainer}>
                    <div style={styles.logoWrapper}>
                        <span style={styles.logoIcon}>⚡</span>
                        <div style={styles.logoGlow}></div>
                    </div>
                    <h1 style={styles.title}>Momentum</h1>
                    <div style={styles.tagline}>React ❤️ Go</div>
                </div>
                
                <p style={styles.subtitle}>
                    The most amazing way to build modern web applications
                </p>
                
                <div style={styles.features}>
                    <div style={styles.feature}>
                        <span style={styles.featureIcon}>🚀</span>
                        <span>Fast</span>
                    </div>
                    <div style={styles.feature}>
                        <span style={styles.featureIcon}>🎯</span>
                        <span>Safe</span>
                    </div>
                    <div style={styles.feature}>
                        <span style={styles.featureIcon}>⚡</span>
                        <span>Powerful</span>
                    </div>
                </div>

                <div style={styles.actions}>
                    <a 
                        href="https://golang.org/doc/" 
                        target="_blank" 
                        rel="noopener noreferrer" 
                        style={styles.primaryButton}
                    >
                        <span style={styles.buttonIcon}>📚</span>
                        Documentation
                        <span style={styles.buttonGlow}></span>
                    </a>
                    <a 
                        href="https://github.com" 
                        target="_blank" 
                        rel="noopener noreferrer" 
                        style={styles.secondaryButton}
                    >
                        <span style={styles.buttonIcon}>⭐</span>
                        GitHub
                    </a>
                </div>

                <div style={styles.footer}>
                    <p style={styles.footerText}>
                        Built with <span style={styles.heartbeat}>💙</span> using the power of Go and React
                    </p>
                </div>
            </div>
        </div>
    );
};

type StyleMap = {
    [key: string]: CSSProperties;
};

const styles: StyleMap = {
    container: {
        minHeight: "100vh",
        background: "linear-gradient(135deg, #667eea 0%, #764ba2 100%)",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        padding: "2rem",
        fontFamily: "'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif",
        position: "relative",
        overflow: "hidden",
    },
    background: {
        position: "absolute",
        top: 0,
        left: 0,
        right: 0,
        bottom: 0,
        zIndex: 1,
    },
    gradientOrb1: {
        position: "absolute",
        top: "10%",
        left: "10%",
        width: "300px",
        height: "300px",
        background: "radial-gradient(circle, rgba(255,255,255,0.1) 0%, transparent 70%)",
        borderRadius: "50%",
        animation: "float 6s ease-in-out infinite",
    },
    gradientOrb2: {
        position: "absolute",
        top: "60%",
        right: "10%",
        width: "200px",
        height: "200px",
        background: "radial-gradient(circle, rgba(255,255,255,0.08) 0%, transparent 70%)",
        borderRadius: "50%",
        animation: "float 8s ease-in-out infinite reverse",
    },
    gradientOrb3: {
        position: "absolute",
        bottom: "20%",
        left: "20%",
        width: "150px",
        height: "150px",
        background: "radial-gradient(circle, rgba(255,255,255,0.06) 0%, transparent 70%)",
        borderRadius: "50%",
        animation: "float 7s ease-in-out infinite",
    },
    content: {
        textAlign: "center" as const,
        maxWidth: "600px",
        position: "relative",
        zIndex: 10,
        backdropFilter: "blur(10px)",
        backgroundColor: "rgba(255, 255, 255, 0.95)",
        borderRadius: "24px",
        padding: "3rem 2.5rem",
        boxShadow: "0 25px 50px -12px rgba(0, 0, 0, 0.25), 0 0 0 1px rgba(255, 255, 255, 0.05)",
        border: "1px solid rgba(255, 255, 255, 0.2)",
    },
    logoContainer: {
        marginBottom: "2rem",
    },
    logoWrapper: {
        position: "relative",
        display: "inline-block",
        marginBottom: "1rem",
    },
    logoIcon: {
        fontSize: "4rem",
        display: "block",
        filter: "drop-shadow(0 0 20px rgba(102, 126, 234, 0.5))",
        position: "relative",
        zIndex: 2,
    },
    logoGlow: {
        position: "absolute",
        top: "50%",
        left: "50%",
        transform: "translate(-50%, -50%)",
        width: "80px",
        height: "80px",
        background: "radial-gradient(circle, rgba(102, 126, 234, 0.3) 0%, transparent 70%)",
        borderRadius: "50%",
        animation: "pulse 2s ease-in-out infinite",
        zIndex: 1,
    },
    title: {
        fontSize: "3rem",
        fontWeight: "800",
        background: "linear-gradient(135deg, #667eea 0%, #764ba2 100%)",
        WebkitBackgroundClip: "text",
        WebkitTextFillColor: "transparent",
        backgroundClip: "text",
        margin: "0 0 0.5rem 0",
        letterSpacing: "-0.025em",
    },
    tagline: {
        fontSize: "1rem",
        color: "#6b7280",
        fontWeight: "500",
        letterSpacing: "0.05em",
    },
    subtitle: {
        fontSize: "1.25rem",
        color: "#374151",
        marginBottom: "2rem",
        fontWeight: "400",
        lineHeight: 1.5,
    },
    features: {
        display: "flex",
        justifyContent: "center",
        gap: "2rem",
        marginBottom: "2.5rem",
        flexWrap: "wrap" as const,
    },
    feature: {
        display: "flex",
        alignItems: "center",
        gap: "0.5rem",
        color: "#374151",
        fontSize: "0.9rem",
        fontWeight: "500",
    },
    featureIcon: {
        fontSize: "1.2rem",
    },
    infoCard: {
        position: "relative",
        background: "linear-gradient(135deg, #f8fafc 0%, #f1f5f9 100%)",
        border: "1px solid #e2e8f0",
        borderRadius: "16px",
        padding: "2rem",
        marginBottom: "2.5rem",
        overflow: "hidden",
    },
    infoGradient: {
        position: "absolute",
        top: 0,
        left: 0,
        right: 0,
        height: "4px",
        background: "linear-gradient(90deg, #667eea 0%, #764ba2 100%)",
    },
    infoContent: {
        position: "relative",
        zIndex: 2,
    },
    infoTitle: {
        fontSize: "1.25rem",
        fontWeight: "700",
        color: "#1f2937",
        marginBottom: "1rem",
        margin: "0 0 1rem 0",
    },
    infoText: {
        color: "#4b5563",
        fontSize: "1rem",
        lineHeight: 1.6,
        marginBottom: "1.5rem",
        margin: "0 0 1.5rem 0",
    },
    techStack: {
        display: "flex",
        justifyContent: "center",
        gap: "0.75rem",
        flexWrap: "wrap" as const,
    },
    techBadge: {
        backgroundColor: "#667eea",
        color: "white",
        padding: "0.4rem 0.8rem",
        borderRadius: "20px",
        fontSize: "0.8rem",
        fontWeight: "600",
        boxShadow: "0 2px 4px rgba(102, 126, 234, 0.2)",
    },
    actions: {
        display: "flex",
        gap: "1rem",
        justifyContent: "center",
        marginBottom: "2rem",
        flexWrap: "wrap" as const,
    },
    primaryButton: {
        display: "inline-flex",
        alignItems: "center",
        gap: "0.4rem",
        background: "linear-gradient(135deg, #8b9dc3 0%, #9ca3af 100%)",
        color: "white",
        textDecoration: "none",
        padding: "0.5rem 1rem",
        borderRadius: "8px",
        fontSize: "0.85rem",
        fontWeight: "500",
        transition: "all 0.2s ease",
        position: "relative",
        overflow: "hidden",
        boxShadow: "0 2px 8px rgba(139, 157, 195, 0.25)",
        border: "none",
        cursor: "pointer",
    },
    secondaryButton: {
        display: "inline-flex",
        alignItems: "center",
        gap: "0.4rem",
        backgroundColor: "transparent",
        color: "#6b7280",
        textDecoration: "none",
        padding: "0.5rem 1rem",
        borderRadius: "8px",
        fontSize: "0.85rem",
        fontWeight: "500",
        transition: "all 0.2s ease",
        border: "1px solid #d1d5db",
        cursor: "pointer",
    },
    buttonIcon: {
        fontSize: "1rem",
    },
    buttonGlow: {
        position: "absolute",
        top: 0,
        left: "-100%",
        width: "100%",
        height: "100%",
        background: "linear-gradient(90deg, transparent, rgba(255,255,255,0.2), transparent)",
        transition: "left 0.5s ease",
    },
    footer: {
        borderTop: "1px solid #e5e7eb",
        paddingTop: "1.5rem",
    },
    footerText: {
        color: "#6b7280",
        fontSize: "0.9rem",
        margin: 0,
        fontWeight: "400",
    },
    heartbeat: {
        display: "inline-block",
        animation: "heartbeat 1.5s ease-in-out infinite",
    },
};

// Add CSS animations
if (typeof document !== 'undefined') {
    const style = document.createElement('style');
    style.textContent = `
        @keyframes float {
            0%, 100% { transform: translateY(0px); }
            50% { transform: translateY(-20px); }
        }
        
        @keyframes pulse {
            0%, 100% { opacity: 0.3; transform: translate(-50%, -50%) scale(1); }
            50% { opacity: 0.6; transform: translate(-50%, -50%) scale(1.1); }
        }
        
        @keyframes heartbeat {
            0%, 100% { transform: scale(1); }
            50% { transform: scale(1.1); }
        }
        
        .primary-button:hover .button-glow {
            left: 100%;
        }
        
        .primary-button:hover {
            transform: translateY(-2px);
            box-shadow: 0 8px 25px rgba(102, 126, 234, 0.6);
        }
        
        .secondary-button:hover {
            background-color: rgba(102, 126, 234, 0.05);
            border-color: #667eea;
            transform: translateY(-2px);
        }
    `;
    document.head.appendChild(style);
}

// setupComponentHMR("Welcome");