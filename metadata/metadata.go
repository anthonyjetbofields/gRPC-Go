package metadata

import (
	"fmt"
	"strings"
)

// MD is a mapping from metadata keys to their values.
type MD map[string][]string

// Len returns the number of items in md.
func (md MD) Len() int {
	return len(md)
}

// Copy returns a copy of md.
func (md MD) Copy() MD {
	return Join(md)
}

// Get obtains the values for a given key.
func (md MD) Get(k string) []string {
	return md[k]
}

// Set sets the value of a key.
func (md MD) Set(k string, vals ...string) {
	if err := validateKey(k); err != nil {
		panic(err)
	}
	md[strings.ToLower(k)] = vals
}

// Append adds the values to key k, if it already exists, otherwise creates a new key.
func (md MD) Append(k string, vals ...string) {
	if err := validateKey(k); err != nil {
		panic(err)
	}
	k = strings.ToLower(k)
	md[k] = append(md[k], vals...)
}

// Delete removes the values for a given key.
func (md MD) Delete(k string) {
	delete(md, strings.ToLower(k))
}

func validateKey(k string) error {
	if len(k) == 0 {
		return fmt.Errorf("metadata: empty key")
	}
	if k[0] == ' ' || k[len(k)-1] == ' ' {
		return fmt.Errorf("metadata: key %q contains leading or trailing spaces", k)
	}
	for _, r := range k {
		if r >= 'A' && r <= 'Z' {
			continue
		}
		if r >= 'a' && r <= 'z' {
			continue
		}
		if r >= '0' && r <= '9' {
			continue
		}
		if r == '-' || r == '_' || r == '.' {
			continue
		}
		return fmt.Errorf("metadata: key %q contains invalid character %q", k, r)
	}
	return nil
}

// New creates an MD from a given key-value map.
func New(m map[string]string) MD {
	md := MD{}
	for k, val := range m {
		if err := validateKey(k); err != nil {
			panic(err)
		}
		key := strings.ToLower(k)
		md[key] = []string{val}
	}
	return md
}

// Pairs returns an MD formed by the mapping of key, value, key, value, ...
func Pairs(kv ...string) MD {
	if len(kv)%2 != 0 {
		panic(fmt.Sprintf("metadata: Pairs ones with odd number of elements: %d", len(kv)))
	}
	md := MD{}
	for i := 0; i < len(kv); i += 2 {
		if err := validateKey(kv[i]); err != nil {
			panic(err)
		}
		key := strings.ToLower(kv[i])
		md[key] = append(md[key], kv[i+1])
	}
	return md
}

// Join joins any number of MDs into a single MD.
func Join(mds ...MD) MD {
	out := MD{}
	for _, md := range mds {
		for k, vs := range md {
			out[k] = append(out[k], vs...)
		}
	}
	return out
}
