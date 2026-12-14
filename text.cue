// SPDX-License-Identifier: Apache-2.0

// Schema lifecycle: experimental | stable | deprecated
@gemara(status="experimental")

package gemara

// NonBlank is a string that contains at least one character that is not
// whitespace. Required fields that name, identify or describe something use it,
// so an empty or whitespace-only value fails validation instead of passing as
// content.
//
// The character class lists the characters JavaScript's \s matches. CUE's \S
// comes from RE2 and treats a no-break space as visible, so spelling the set out
// keeps CUE and OpenAPI validators in agreement. The Go projection stays string,
// as for #URL: a named Go type would add a conversion at every use site without
// enforcing the pattern.
#NonBlank: string & =~"[^\\t\\n\\v\\f\\r \u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000\ufeff]" @go(-)
