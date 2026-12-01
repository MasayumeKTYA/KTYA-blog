import http from "@/utils/http.ts";

/**
 * 发送邮件
 * @param email 邮件地址
 */
export function sendEmail(email: string) {
  return http({
    url: "/user/email/code",
    data: {
      email: email,
    },
    method: "post",
  });
}
