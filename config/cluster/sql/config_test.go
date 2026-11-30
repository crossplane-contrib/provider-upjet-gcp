// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: CC0-1.0

package sql

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestUserNameFromID(t *testing.T) {
	type args struct {
		id       string
		host     string
		instance string
	}
	type want struct {
		name string
		err  error
	}
	cases := map[string]struct {
		args args
		want want
	}{
		"BuiltInUserEmptyHost": {
			args: args{id: "postgres//my-instance", instance: "my-instance"},
			want: want{name: "postgres"},
		},
		"MySQLUserWithHost": {
			args: args{id: "admin/%/my-instance", host: "%", instance: "my-instance"},
			want: want{name: "admin"},
		},
		// The host can contain the separator too; the external name of such
		// an existing user must stay "admin".
		"MySQLUserWithCIDRHost": {
			args: args{id: "admin/10.0.0.0/24/my-instance", host: "10.0.0.0/24", instance: "my-instance"},
			want: want{name: "admin"},
		},
		"ServiceAccountUser": {
			args: args{id: "sa@my-project.iam//my-instance", instance: "my-instance"},
			want: want{name: "sa@my-project.iam"},
		},
		"WorkloadPrincipalWithSlashes": {
			args: args{id: "ns/my-namespace/sa/my-ksa//my-instance", instance: "my-instance"},
			want: want{name: "ns/my-namespace/sa/my-ksa"},
		},
		"WorkloadPrincipalWithCIDRHost": {
			args: args{id: "ns/my-namespace/sa/my-ksa/10.0.0.0/24/my-instance", host: "10.0.0.0/24", instance: "my-instance"},
			want: want{name: "ns/my-namespace/sa/my-ksa"},
		},
		// Without host and instance in the state, keep the previous result.
		"NoInstanceInState": {
			args: args{id: "admin/10.0.0.0/24/my-instance"},
			want: want{name: "admin"},
		},
		"Malformed": {
			args: args{id: "/my-instance"},
			want: want{err: cmpopts.AnyError},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := userNameFromID(tc.args.id, tc.args.host, tc.args.instance)
			if diff := cmp.Diff(tc.want.err, err, cmpopts.EquateErrors()); diff != "" {
				t.Errorf("userNameFromID(...): -want error, +got error:\n%s", diff)
			}
			if diff := cmp.Diff(tc.want.name, got); diff != "" {
				t.Errorf("userNameFromID(...): -want, +got:\n%s", diff)
			}
		})
	}
}
