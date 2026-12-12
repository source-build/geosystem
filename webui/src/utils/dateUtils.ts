import dayjs from "dayjs";

export function calculateAge(birthDateString: string): number {
  const today = dayjs();
  const birthDate = dayjs(birthDateString);

  if (!birthDate.isValid()) {
    throw new Error("Invalid birth date");
  }

  let age = today.year() - birthDate.year();

  const isBirthdayNotReached =
    today.month() < birthDate.month() ||
    (today.month() === birthDate.month() && today.date() < birthDate.date());

  if (isBirthdayNotReached) {
    age--;
  }

  return age >= 0 ? age : 0;
}
