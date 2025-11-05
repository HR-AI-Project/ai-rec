import { FormEvent, useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  completePasskeyAuthentication,
  startPasskeyAuthentication,
  verifyTOTP
} from "../api/auth";
import { useAuthContext } from "../context/AuthContext";

const MFAVerifyPage = () => {
  const navigate = useNavigate();
  const { preAuth, clear } = useAuthContext();
  const [selected, setSelected] = useState<string | null>(null);
  const [code, setCode] = useState("");
  const [status, setStatus] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (!preAuth) {
      navigate("/");
      return;
    }
    setSelected(preAuth.methods[0] ?? null);
  }, [preAuth, navigate]);

  if (!preAuth) {
    return null;
  }

  const handleTOTP = async (evt: FormEvent) => {
    evt.preventDefault();
    setLoading(true);
    setError(null);
    try {
      await verifyTOTP(preAuth.token, code);
      setStatus("MFA success. You are authenticated.");
      clear();
    } catch {
      setError("Invalid code. Try again.");
    } finally {
      setLoading(false);
    }
  };

  const handlePasskey = async () => {
    setLoading(true);
    setError(null);
    try {
      await startPasskeyAuthentication(preAuth.token);
      await completePasskeyAuthentication(preAuth.token);
      setStatus(
        "Passkey verified. Session cookies stored—ready to redirect into the app."
      );
      clear();
    } catch {
      setError("Passkey authentication failed. Retry or enroll TOTP.");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="layout">
      <div className="card">
        <div className="badge">Verify MFA</div>
        <h1>Complete login</h1>
        <p>Select your method and finish signing in.</p>

        <div className="methods">
          {preAuth.methods.map((method) => (
            <button
              key={method}
              className={selected === method ? "active" : ""}
              onClick={() => setSelected(method)}
            >
              {method === "totp" ? "Authenticator code" : "Passkey"}
            </button>
          ))}
        </div>

        {selected === "totp" && (
          <form onSubmit={handleTOTP} style={{ marginTop: 24 }}>
            <div className="form-group">
              <label>6-digit code</label>
              <input
                type="text"
                inputMode="numeric"
                value={code}
                onChange={(e) => setCode(e.target.value)}
                placeholder="123456"
                required
              />
            </div>
            <button disabled={loading} type="submit">
              {loading ? "Verifying…" : "Verify code"}
            </button>
          </form>
        )}

        {selected === "passkey" && (
          <div style={{ marginTop: 24 }}>
            <p>Use your device prompt to finish with a registered passkey.</p>
            <button disabled={loading} onClick={handlePasskey}>
              {loading ? "Waiting for device…" : "Use passkey"}
            </button>
          </div>
        )}

        {status && (
          <p style={{ color: "#15803d", marginTop: 16, fontWeight: 600 }}>
            {status}
          </p>
        )}
        {error && (
          <p style={{ color: "#dc2626", marginTop: 16, fontWeight: 600 }}>
            {error}
          </p>
        )}
      </div>
    </div>
  );
};

export default MFAVerifyPage;
