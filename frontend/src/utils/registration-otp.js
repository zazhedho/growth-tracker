export function cooldownSeconds(value) {
  const seconds = Number(value);
  return Number.isSafeInteger(seconds) && seconds > 0 ? seconds : 0;
}

export function registrationOTP(result) {
  return result?.ok && result.data?.otp_enabled === true ? cooldownSeconds(result.data.otp_cooldown) : null;
}

export function remainingSeconds(deadline, now) {
  return Math.max(0, Math.ceil((deadline - now) / 1000));
}
