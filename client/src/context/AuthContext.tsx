import { createContext, ReactNode, useContext, useState } from "react";

type PreAuth = {
  token: string;
  methods: string[];
};

type AuthContextValue = {
  preAuth: PreAuth | null;
  setPreAuth: (preAuth: PreAuth) => void;
  clear: () => void;
};

const AuthContext = createContext<AuthContextValue | undefined>(undefined);

export const AuthProvider = ({ children }: { children: ReactNode }) => {
  const [preAuth, setState] = useState<PreAuth | null>(null);

  const setPreAuth = (value: PreAuth) => setState(value);
  const clear = () => setState(null);

  return (
    <AuthContext.Provider value={{ preAuth, setPreAuth, clear }}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuthContext = () => {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuthContext must be used within AuthProvider");
  }
  return ctx;
};
