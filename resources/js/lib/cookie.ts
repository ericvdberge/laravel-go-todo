// cookie returns a cookie's value, such as the XSRF-TOKEN that Laravel sets
// for the X-XSRF-TOKEN header of requests sent with fetch.
export function cookie(name: string): string {
    const match = document.cookie.match(new RegExp(`(?:^|; )${name}=([^;]*)`));
    return match ? decodeURIComponent(match[1]) : '';
}
