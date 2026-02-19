"use client";

import { useAuth } from "@/context/AuthContext";

export default function Home() {
  const { user, logout } = useAuth();

  if (!user) {
    return (
      <div>
        <h1>Not logged in</h1>
        <a href={`${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/api/v1/auth/google/start`}>
          Login with Google
        </a>
      </div>
    );
  }

  return (
    <div>
      <h1>Welcome {user.email}</h1>
      <button onClick={logout}>Logout</button>
    </div>
  );
}
