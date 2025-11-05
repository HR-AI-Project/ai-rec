export type CredentialDescriptorJSON = {
  type: PublicKeyCredentialType;
  id: string;
  transports?: AuthenticatorTransport[];
};

export type PublicKeyCredentialCreationOptionsJSON = {
  challenge: string;
  rp: PublicKeyCredentialRpEntity;
  user: PublicKeyCredentialUserEntity & { id: string };
  pubKeyCredParams: PublicKeyCredentialParameters[];
  timeout?: number;
  attestation?: AttestationConveyancePreference;
  authenticatorSelection?: AuthenticatorSelectionCriteria;
  excludeCredentials?: CredentialDescriptorJSON[];
  extensions?: AuthenticationExtensionsClientInputs;
};

export type PublicKeyCredentialRequestOptionsJSON = {
  challenge: string;
  timeout?: number;
  rpId?: string;
  allowCredentials?: CredentialDescriptorJSON[];
  userVerification?: UserVerificationRequirement;
  extensions?: AuthenticationExtensionsClientInputs;
};

export type CredentialAttestationJSON = {
  id: string;
  rawId: string;
  type: PublicKeyCredentialType;
  authenticatorAttachment?: AuthenticatorAttachment | null;
  response: {
    clientDataJSON: string;
    attestationObject: string;
    transports?: AuthenticatorTransport[];
  };
  clientExtensionResults: AuthenticationExtensionsClientOutputs;
};

export type CredentialAssertionJSON = {
  id: string;
  rawId: string;
  type: PublicKeyCredentialType;
  authenticatorAttachment?: AuthenticatorAttachment | null;
  response: {
    clientDataJSON: string;
    authenticatorData: string;
    signature: string;
    userHandle?: string | null;
  };
  clientExtensionResults: AuthenticationExtensionsClientOutputs;
};

const base64UrlToArrayBuffer = (value: string): ArrayBuffer => {
  const padding = '='.repeat((4 - (value.length % 4)) % 4);
  const base64 = (value + padding).replace(/-/g, '+').replace(/_/g, '/');
  const raw = window.atob(base64);
  const buffer = new Uint8Array(raw.length);
  for (let i = 0; i < raw.length; i += 1) {
    buffer[i] = raw.charCodeAt(i);
  }
  return buffer.buffer;
};

const arrayBufferToBase64Url = (value: ArrayBuffer): string => {
  const bytes = new Uint8Array(value);
  let binary = '';
  bytes.forEach((b) => {
    binary += String.fromCharCode(b);
  });
  const base64 = window.btoa(binary);
  return base64.replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/u, '');
};

export const creationOptionsFromJSON = (
  json: PublicKeyCredentialCreationOptionsJSON
): PublicKeyCredentialCreationOptions => ({
  ...json,
  challenge: base64UrlToArrayBuffer(json.challenge),
  user: {
    ...json.user,
    id: base64UrlToArrayBuffer(json.user.id),
  },
  excludeCredentials: json.excludeCredentials?.map((cred) => ({
    type: cred.type as PublicKeyCredentialType,
    id: base64UrlToArrayBuffer(cred.id),
    transports: cred.transports as AuthenticatorTransport[] | undefined,
  })) as PublicKeyCredentialDescriptor[] | undefined,
});

export const requestOptionsFromJSON = (
  json: PublicKeyCredentialRequestOptionsJSON
): PublicKeyCredentialRequestOptions => ({
  ...json,
  challenge: base64UrlToArrayBuffer(json.challenge),
  allowCredentials: json.allowCredentials?.map((cred) => ({
    type: cred.type as PublicKeyCredentialType,
    id: base64UrlToArrayBuffer(cred.id),
    transports: cred.transports as AuthenticatorTransport[] | undefined,
  })) as PublicKeyCredentialDescriptor[] | undefined,
});

export const attestationResponseToJSON = (
  credential: PublicKeyCredential
): CredentialAttestationJSON => {
  const response = credential.response as AuthenticatorAttestationResponse;
  return {
    id: credential.id,
    rawId: arrayBufferToBase64Url(credential.rawId),
    type: credential.type as PublicKeyCredentialType,
    authenticatorAttachment: (credential.authenticatorAttachment ?? null) as
      | AuthenticatorAttachment
      | null,
    response: {
      clientDataJSON: arrayBufferToBase64Url(response.clientDataJSON),
      attestationObject: arrayBufferToBase64Url(response.attestationObject),
      transports: (response.getTransports?.() ?? undefined) as
        | AuthenticatorTransport[]
        | undefined,
    },
    clientExtensionResults: credential.getClientExtensionResults(),
  };
};

export const assertionResponseToJSON = (
  credential: PublicKeyCredential
): CredentialAssertionJSON => {
  const response = credential.response as AuthenticatorAssertionResponse;
  return {
    id: credential.id,
    rawId: arrayBufferToBase64Url(credential.rawId),
    type: credential.type as PublicKeyCredentialType,
    authenticatorAttachment: (credential.authenticatorAttachment ?? null) as
      | AuthenticatorAttachment
      | null,
    response: {
      clientDataJSON: arrayBufferToBase64Url(response.clientDataJSON),
      authenticatorData: arrayBufferToBase64Url(response.authenticatorData),
      signature: arrayBufferToBase64Url(response.signature),
      userHandle: response.userHandle
        ? arrayBufferToBase64Url(response.userHandle)
        : undefined,
    },
    clientExtensionResults: credential.getClientExtensionResults(),
  };
};

export const isWebAuthnSupported = (): boolean =>
  typeof window !== 'undefined' && !!window.PublicKeyCredential;
