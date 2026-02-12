"use client";

import { useAuth } from "@/context/AuthContext";

export default function Home() {
  const { user, logout } = useAuth();

  if (!user) {
    return (
      <div>
        <h1>Not logged in</h1>
        <a href="http://localhost:8080/auth/google/start">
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
