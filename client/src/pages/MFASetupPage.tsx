import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  completePasskeyRegistration,
  enrollTOTP,
  startPasskeyRegistration
} from "../api/auth";
import { useAuthContext } from "../context/AuthContext";
import {
  attestationResponseToJSON,
  creationOptionsFromJSON,
  isWebAuthnSupported
} from "../utils/webauthn";

const MFASetupPage = () => {
  const navigate = useNavigate();
  const { preAuth } = useAuthContext();
  const [method, setMethod] = useState<string | null>(null);
  const [totpSecret, setTotpSecret] = useState<string | null>(null);
  const [totpUri, setTotpUri] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [status, setStatus] = useState<string | null>(null);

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

  const registerPasskey = async () => {
    if (!preAuth) {
      navigate("/");
      return;
    }
    if (!isWebAuthnSupported()) {
      setError("Passkeys are not supported in this browser.");
      return;
    }
    try {
      setLoading(true);
      setError(null);
      setStatus(null);
      const { publicKey } = await startPasskeyRegistration(preAuth.token);
      const options = creationOptionsFromJSON(publicKey);
      const credential = (await navigator.credentials.create({
        publicKey: options
      })) as PublicKeyCredential | null;
      if (!credential) {
        throw new Error("No credential returned");
      }
      const payload = attestationResponseToJSON(credential);
      await completePasskeyRegistration(preAuth.token, payload);
      setStatus("Passkey registered successfully. Continue to verification.");
      navigate("/mfa-verify");
    } catch (err) {
      const message =
        err instanceof Error ? err.message : "Unable to register passkey.";
      setError(message);
    } finally {
      setLoading(false);
    }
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
            WebAuthn API. Register a passkey on this device to streamline future
            logins.
          </p>
          <button disabled={loading} onClick={registerPasskey}>
            {loading ? "Waiting for device…" : "Register passkey"}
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
              onClick={() => {
                setStatus(null);
                setError(null);
                setMethod(m);
              }}
            >
              {m === "totp" ? "Authenticator app" : "Passkey"}
            </button>
          ))}
        </div>

        {error && <p style={{ color: "#dc2626" }}>{error}</p>}
        {status && (
          <p style={{ color: "#15803d", marginTop: 12, fontWeight: 600 }}>
            {status}
          </p>
        )}
        <div style={{ marginTop: 24 }}>{renderContent()}</div>
      </div>
    </div>
  );
};

export default MFASetupPage;
