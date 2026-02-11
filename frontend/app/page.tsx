"use client";

import { useEffect, useState } from "react";
import { getCurrentUser, User } from "@/lib/auth";
import Image from "next/image";
import styles from "./page.module.css";

export default function Home() {
  const [user, setUser] = useState<User | null>(null);

  useEffect(() => {
    // Poll for user update (simple way to handle client-side navigation update)
    const interval = setInterval(() => {
        const u = getCurrentUser();
        if (u) setUser(u);
    }, 500);
    return () => clearInterval(interval);
  }, []);

  return (
    <div className={styles.page}>
      <main className={styles.main}>
        
        <div style={{ padding: "2rem", border: "1px solid #ccc", marginBottom: "2rem" }}>
            {user ? (
                <div>
                    <h2>✅ You are logged in!</h2>
                    <p>Welcome back, <strong>{user.email}</strong></p>
                    <a 
                        href="/dashboard"
                        style={{ display: "inline-block", marginTop: "10px", padding: "10px 20px", background: "green", color: "white", borderRadius: "5px", textDecoration: "none"}}
                    >
                        Go to Dashboard
                    </a>
                </div>
            ) : (
                <div>
                    <h2>❌ Not logged in</h2>
                    <a 
                        href="http://localhost:8080/auth/google/start"
                        style={{ padding: "10px 20px", background: "blue", color: "white", borderRadius: "5px", textDecoration: "none"}}
                    >
                        Login with Google
                    </a>
                </div>
            )}
        </div>

        <Image
          className={styles.logo}
          src="/next.svg"
          alt="Next.js logo"
          width={100}
          height={20}
          priority
        />
        <div className={styles.intro}>
          <h1>To get started, edit the page.tsx file.</h1>
          <p>
            Looking for a starting point or more instructions? Head over to{" "}
            <a
              href="https://vercel.com/templates?framework=next.js&utm_source=create-next-app&utm_medium=appdir-template-tw&utm_campaign=create-next-app"
              target="_blank"
              rel="noopener noreferrer"
            >
              Templates
            </a>{" "}
            or the{" "}
            <a
              href="https://nextjs.org/learn?utm_source=create-next-app&utm_medium=appdir-template-tw&utm_campaign=create-next-app"
              target="_blank"
              rel="noopener noreferrer"
            >
              Learning
            </a>{" "}
            center.
          </p>
        </div>
        <div className={styles.ctas}>
          <a
            className={styles.primary}
            href="https://vercel.com/new?utm_source=create-next-app&utm_medium=appdir-template&utm_campaign=create-next-app"
            target="_blank"
            rel="noopener noreferrer"
          >
            <Image
              className={styles.logo}
              src="/vercel.svg"
              alt="Vercel logomark"
              width={16}
              height={16}
            />
            Deploy Now
          </a>
          <a
            className={styles.secondary}
            href="https://nextjs.org/docs?utm_source=create-next-app&utm_medium=appdir-template&utm_campaign=create-next-app"
            target="_blank"
            rel="noopener noreferrer"
          >
            Documentation
          </a>
        </div>
      </main>
    </div>
  );
}
