#!/usr/bin/env bash
# 博客 API 端到端测试脚本（基于 curl，不依赖 Postman）
#
# 用法：
#   1. 启动服务：go run .
#   2. 执行脚本：./scripts/api_test.sh          （默认地址 http://127.0.0.1:8080）
#      或：BASE_URL=http://127.0.0.1:8080 ./scripts/api_test.sh
#
# 脚本会自行创建带随机后缀的测试用户，不会影响已有数据。

set -uo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
SUFFIX="$(date +%s)"
USER_A="alice_${SUFFIX}"
USER_B="bob_${SUFFIX}"
PASS_A="secret123"
PASS_B="secret123"
EMAIL_A="${USER_A}@example.com"
EMAIL_B="${USER_B}@example.com"

TOKEN=""
TOKEN_B=""
PASS_COUNT=0
FAIL_COUNT=0
RESULTS=()

RED=$'\033[31m'; GREEN=$'\033[32m'; RESET=$'\033[0m'

# request <方法> <路径> [请求体] —— 输出 "<状态码>\n<响应体>"
request() {
  local method="$1" path="$2" body="${3:-}"
  local args=(-s -o /dev/stdout -w $'\n%{http_code}' -X "$method" "${BASE_URL}${path}"
              -H 'Content-Type: application/json')
  if [[ -n "$TOKEN" ]]; then
    args+=(-H "Authorization: Bearer ${TOKEN}")
  fi
  if [[ -n "$body" ]]; then
    args+=(-d "$body")
  fi
  curl "${args[@]}"
}

# check <用例名> <期望状态码> <方法> <路径> [请求体]
check() {
  local name="$1" want="$2" method="$3" path="$4" body="${5:-}"
  local out status resp
  out="$(request "$method" "$path" "$body")"
  status="$(printf '%s' "$out" | tail -n1)"
  resp="$(printf '%s' "$out" | sed '$d')"

  if [[ "$status" == "$want" ]]; then
    PASS_COUNT=$((PASS_COUNT + 1))
    RESULTS+=("PASS|${name}|${method} ${path}|${status}|${want}|")
    printf '%s[PASS]%s %-42s %s (期望 %s)\n' "$GREEN" "$RESET" "$name" "$status" "$want"
  else
    FAIL_COUNT=$((FAIL_COUNT + 1))
    RESULTS+=("FAIL|${name}|${method} ${path}|${status}|${want}|${resp}")
    printf '%s[FAIL]%s %-42s %s (期望 %s)\n      响应: %s\n' "$RED" "$RESET" "$name" "$status" "$want" "$resp"
  fi
}

# json_get <json> <key> 提取顶层字符串字段
json_get() {
  printf '%s' "$1" | grep -o "\"$2\":\"[^\"]*\"" | head -1 | sed "s/\"$2\":\"//; s/\"$//"
}
# json_get_num <json> <key> 提取顶层数字字段
json_get_num() {
  printf '%s' "$1" | grep -o "\"$2\":[0-9]*" | head -1 | sed "s/\"$2\"://"
}

echo "测试目标: ${BASE_URL}"
echo "测试用户: ${USER_A} / ${USER_B}"
echo "------------------------------------------------------------"

# ---------- 1. 健康检查 ----------
TOKEN=""
check "健康检查" 200 GET "/health"

# ---------- 2. 注册 ----------
check "注册用户A" 201 POST "/api/v1/auth/register" \
  "$(printf '{"username":"%s","password":"%s","email":"%s"}' "$USER_A" "$PASS_A" "$EMAIL_A")"
check "重复注册(同名同邮箱)" 409 POST "/api/v1/auth/register" \
  "$(printf '{"username":"%s","password":"%s","email":"%s"}' "$USER_A" "$PASS_A" "$EMAIL_A")"
check "重复注册(同名不同邮箱)" 409 POST "/api/v1/auth/register" \
  "$(printf '{"username":"%s","password":"%s","email":"%s"}' "$USER_A" "$PASS_A" "other_${SUFFIX}@example.com")"
check "注册参数非法(邮箱格式)" 400 POST "/api/v1/auth/register" \
  "$(printf '{"username":"%s","password":"%s","email":"bad-email"}' "bad_${SUFFIX}" "$PASS_A")"
check "注册参数非法(密码过短)" 400 POST "/api/v1/auth/register" \
  "$(printf '{"username":"%s","password":"123","email":"%s"}' "bad_${SUFFIX}" "bad_${SUFFIX}@example.com")"
check "注册参数非法(缺字段)" 400 POST "/api/v1/auth/register" "$(printf '{"username":"%s"}' "bad_${SUFFIX}")"

# ---------- 3. 登录 ----------
LOGIN_RESP="$(request POST "/api/v1/auth/login" "$(printf '{"username":"%s","password":"%s"}' "$USER_A" "$PASS_A")")"
LOGIN_BODY="$(printf '%s' "$LOGIN_RESP" | sed '$d')"
TOKEN="$(json_get "$LOGIN_BODY" token)"
if [[ -n "$TOKEN" ]]; then
  PASS_COUNT=$((PASS_COUNT + 1))
  RESULTS+=("PASS|登录成功并获取token|POST /api/v1/auth/login|200|200|")
  printf '%s[PASS]%s %-42s 200 (期望 200)\n' "$GREEN" "$RESET" "登录成功并获取token"
else
  FAIL_COUNT=$((FAIL_COUNT + 1))
  RESULTS+=("FAIL|登录成功并获取token|POST /api/v1/auth/login|-|-|${LOGIN_BODY}")
  printf '%s[FAIL]%s %-42s 响应: %s\n' "$RED" "$RESET" "登录成功并获取token" "$LOGIN_BODY"
fi

check "登录失败(密码错误)" 401 POST "/api/v1/auth/login" \
  "$(printf '{"username":"%s","password":"wrong-password"}' "$USER_A")"
check "登录失败(用户不存在)" 401 POST "/api/v1/auth/login" \
  "$(printf '{"username":"%s","password":"%s"}' "nobody_${SUFFIX}" "$PASS_A")"

# ---------- 4. 鉴权中间件 ----------
SAVED_TOKEN="$TOKEN"
TOKEN=""
check "无token访问受保护接口" 401 GET "/api/v1/users/me"
TOKEN="invalid-token-value"
check "非法token访问受保护接口" 401 GET "/api/v1/users/me"
TOKEN="$SAVED_TOKEN"

check "获取当前用户信息" 200 GET "/api/v1/users/me"

# ---------- 5. 文章 ----------
POST_RESP="$(request POST "/api/v1/posts" '{"title":"第一篇文章","content":"这是正文内容"}')"
POST_BODY="$(printf '%s' "$POST_RESP" | sed '$d')"
POST_ID="$(json_get_num "$POST_BODY" id)"
check "创建文章" 200 POST "/api/v1/posts" '{"title":"校验文章","content":"内容"}'
check "创建文章参数非法(缺标题)" 400 POST "/api/v1/posts" '{"content":"只有正文"}'
check "创建文章参数非法(缺正文)" 400 POST "/api/v1/posts" '{"title":"只有标题"}'
check "获取文章列表" 200 GET "/api/v1/posts?page=1&page_size=10"
check "获取文章详情" 200 GET "/api/v1/posts/${POST_ID}"
check "获取不存在的文章" 404 GET "/api/v1/posts/99999999"
check "获取非法id的文章" 400 GET "/api/v1/posts/abc"

UPDATE_RESP="$(request PUT "/api/v1/posts/${POST_ID}" '{"title":"改过的标题"}')"
UPDATE_BODY="$(printf '%s' "$UPDATE_RESP" | sed '$d')"
if [[ "$(json_get "$UPDATE_BODY" title)" == "改过的标题" ]]; then
  PASS_COUNT=$((PASS_COUNT + 1))
  RESULTS+=("PASS|更新文章标题|PUT /api/v1/posts/:id|200|200|")
  printf '%s[PASS]%s %-42s 200 (期望 200)\n' "$GREEN" "$RESET" "更新文章标题"
else
  FAIL_COUNT=$((FAIL_COUNT + 1))
  RESULTS+=("FAIL|更新文章标题|PUT /api/v1/posts/:id|-|-|${UPDATE_BODY}")
  printf '%s[FAIL]%s %-42s 响应: %s\n' "$RED" "$RESET" "更新文章标题" "$UPDATE_BODY"
fi
check "更新文章(未传任何字段)" 400 PUT "/api/v1/posts/${POST_ID}" '{}'

# ---------- 6. 非作者权限 ----------
check "注册用户B" 201 POST "/api/v1/auth/register" \
  "$(printf '{"username":"%s","password":"%s","email":"%s"}' "$USER_B" "$PASS_B" "$EMAIL_B")"
LOGIN_B="$(request POST "/api/v1/auth/login" "$(printf '{"username":"%s","password":"%s"}' "$USER_B" "$PASS_B")")"
LOGIN_B_BODY="$(printf '%s' "$LOGIN_B" | sed '$d')"
TOKEN_B="$(json_get "$LOGIN_B_BODY" token)"

SAVED_TOKEN="$TOKEN"
TOKEN="$TOKEN_B"
check "非作者更新文章" 403 PUT "/api/v1/posts/${POST_ID}" '{"title":"我要改"}'
check "非作者删除文章" 403 DELETE "/api/v1/posts/${POST_ID}"
TOKEN="$SAVED_TOKEN"

# ---------- 7. 评论 ----------
check "创建评论" 200 POST "/api/v1/posts/${POST_ID}/comments" '{"content":"第一条评论"}'
check "获取评论列表" 200 GET "/api/v1/posts/${POST_ID}/comments"
check "创建评论(内容为空)" 400 POST "/api/v1/posts/${POST_ID}/comments" '{"content":""}'
check "对不存在的文章评论" 404 POST "/api/v1/posts/99999999/comments" '{"content":"无效"}'

# ---------- 8. 删除 ----------
check "删除文章" 200 DELETE "/api/v1/posts/${POST_ID}"
check "删除后查询文章" 404 GET "/api/v1/posts/${POST_ID}"
check "删除后查询评论(级联)" 404 GET "/api/v1/posts/${POST_ID}/comments"

# ---------- 9. 未知路由 ----------
check "访问未知路由" 404 GET "/api/v1/not-exist"

echo "------------------------------------------------------------"
printf '总计: %s%d 通过%s, %s%d 失败%s\n' "$GREEN" "$PASS_COUNT" "$RESET" "$RED" "$FAIL_COUNT" "$RESET"

REPORT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
if [[ -d "${REPORT_DIR}/docs" ]]; then
  {
    printf '结果|用例|请求|实际状态码|期望状态码|响应\n'
    printf '%s\n' "${RESULTS[@]}"
  } > "${REPORT_DIR}/docs/curl-test-report.txt"
  echo "报告已写入: ${REPORT_DIR}/docs/curl-test-report.txt"
fi

[[ "$FAIL_COUNT" -eq 0 ]]
