import axios from "axios";
import type {
  CredentialAssertionJSON,
  CredentialAttestationJSON,
  PublicKeyCredentialCreationOptionsJSON,
  PublicKeyCredentialRequestOptionsJSON
} from "../utils/webauthn";

const client = axios.create({
  baseURL: "/",
  withCredentials: true
});

export const sendMagicLink = async (
  email: string,
  channel: "email" | "sms" = "email",
  phone?: string
) => {
  await client.post("/auth/send-magic-link", {
    email,
    channel,
    phone: phone ?? undefined
  });
};

export type VerifyMagicLinkResponse = {
  status: string;
  preAuthToken: string;
  methods: string[];
};

export const verifyMagicLink = async (token: string) => {
  const res = await client.get<VerifyMagicLinkResponse>("/auth/verify", {
    params: { token }
  });
  return res.data;
};

export type EnrollTOTPResponse = {
  secret: string;
  uri: string;
};

export const enrollTOTP = async (preAuthToken: string) => {
  const res = await client.post<EnrollTOTPResponse>("/auth/mfa/enroll/totp", {
    preAuthToken
  });
  return res.data;
};

export const verifyTOTP = async (preAuthToken: string, code: string) => {
  const res = await client.post("/auth/mfa/verify", {
    preAuthToken,
    method: "totp",
    code
  });
  return res.data;
};

export const startPasskeyRegistration = async (
  preAuthToken: string
): Promise<{ publicKey: PublicKeyCredentialCreationOptionsJSON }> => {
  const res = await client.post<{ publicKey: PublicKeyCredentialCreationOptionsJSON }>(
    "/auth/passkey/register",
    { preAuthToken }
  );
  return res.data;
};

export const completePasskeyRegistration = async (
  preAuthToken: string,
  credential: CredentialAttestationJSON
) => {
  await client.post("/auth/passkey/register/complete", {
    preAuthToken,
    credential
  });
};

export const startPasskeyAuthentication = async (
  preAuthToken: string
): Promise<{ publicKey: PublicKeyCredentialRequestOptionsJSON }> => {
  const res = await client.post<{ publicKey: PublicKeyCredentialRequestOptionsJSON }>(
    "/auth/passkey/authenticate",
    { preAuthToken }
  );
  return res.data;
};

export const completePasskeyAuthentication = async (
  preAuthToken: string,
  credential: CredentialAssertionJSON
) => {
  const res = await client.post("/auth/passkey/authenticate/complete", {
    preAuthToken,
    credential
  });
  return res.data;
};

export const refreshSession = async () => {
  const res = await client.post("/auth/refresh", {});
  return res.data;
};

export const fetchAuditLogs = async () => {
  const res = await client.get("/admin/audit");
  return res.data as { events: Array<any> };
};
