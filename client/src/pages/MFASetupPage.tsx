import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import { enrollTOTP } from "../api/auth";
import { useAuthContext } from "../context/AuthContext";

const MFASetupPage = () => {
  const navigate = useNavigate();
  const { preAuth } = useAuthContext();
  const [method, setMethod] = useState<string | null>(null);
  const [totpSecret, setTotpSecret] = useState<string | null>(null);
  const [totpUri, setTotpUri] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!preAuth) {
      navigate("/");
      return;
    }
    setMethod(preAuth.methods[0] ?? null);
  }, [preAuth, navigate]);

  useEffect(() => {
    const prepare = async () => {
      if (!preAuth || method !== "totp" || totpSecret) return;
      try {
        setLoading(true);
        const res = await enrollTOTP(preAuth.token);
        setTotpSecret(res.secret);
        setTotpUri(res.uri);
      } catch {
        setError("Unable to generate TOTP secret. Retry the magic link.");
      } finally {
        setLoading(false);
      }
    };
    void prepare();
  }, [preAuth, method, totpSecret]);

  const handleContinue = () => {
    navigate("/mfa-verify");
  };

  const renderContent = () => {
    if (method === "totp") {
      return (
        <>
          <p>
            Scan the code or enter the secret in your authenticator app, then
            continue to verify your first code.
          </p>
          <div className="qr">
            {loading ? "Generating…" : "Scan with authenticator"}
          </div>
          <p>
            Secret: <strong>{totpSecret}</strong>
          </p>
          <p style={{ fontSize: 13, color: "#334155" }}>
            If your authenticator prefers a URL, use:
            <br />
            <code style={{ wordBreak: "break-all" }}>{totpUri}</code>
          </p>
          <button onClick={handleContinue}>Continue to verify</button>
        </>
      );
    }

    if (method === "passkey") {
      return (
        <>
          <p>
            Passkey enrollment is available via desktop browsers supporting the
            WebAuthn API. Use the verify screen to complete registration.
          </p>
          <button onClick={() => navigate("/mfa-verify")}>
            Continue to passkey verification
          </button>
        </>
      );
    }

    return <p>Select a method to continue.</p>;
  };

  return (
    <div className="layout">
      <div className="card">
        <div className="badge">Secure your account</div>
        <h1>Enroll multi-factor</h1>
        <p>Select and enroll at least one method before continuing.</p>

        <div className="methods">
          {preAuth?.methods.map((m) => (
            <button
              key={m}
              className={method === m ? "active" : ""}
              onClick={() => setMethod(m)}
            >
              {m === "totp" ? "Authenticator app" : "Passkey"}
            </button>
          ))}
        </div>

        {error && <p style={{ color: "#dc2626" }}>{error}</p>}
        <div style={{ marginTop: 24 }}>{renderContent()}</div>
      </div>
    </div>
  );
};

export default MFASetupPage;
