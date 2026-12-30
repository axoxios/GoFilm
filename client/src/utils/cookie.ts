
const COOKIE_KEY_MAP = {
    'FILM_HISTORY':'filmHistory',
    'FILM_Favorites': `filmFavorites`,
}

const cookieUtil =
    {
        setCookie(name: string, value: any, expire = 30) {
            let d = new Date();
            d.setTime(d.getTime() + (expire * 24 * 60 * 60 * 1000));
            let expires = "expires=" + d.toUTCString();
            document.cookie = name + "=" + encodeURIComponent(value) + "; " + expires + ': path=/';
        },
        getCookie(name: string) {
            let cookies = document.cookie.split('; ');
            for (let i = 0; i < cookies.length; i++) {
                let [k,v] = cookies[i].split("=")
                if (k == name) {
                    return decodeURIComponent(v)
                }
            }
            return "";
        },
        clearCookie(name: string) {
            let d = new Date();
            d.setTime(-1);
            let expires = "expires=" + d.toUTCString();
            document.cookie = name + "=''; " + expires;
        },
    }
export  {cookieUtil, COOKIE_KEY_MAP};
