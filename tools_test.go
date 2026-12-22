package main

import "testing"

func findTool(t *testing.T, name string) tool {
	t.Helper()
	for _, tl := range tools {
		if tl.name == name {
			return tl
		}
	}
	t.Fatalf("tool %q not found", name)
	return tool{}
}

func TestTools(t *testing.T) {
	tests := []struct {
		name, tool, input, want string
		wantErr                 bool
	}{
		{name: "luhn append", tool: "Luhn: append", input: "12345", want: "123455"},
		{name: "luhn append empty", tool: "Luhn: append", wantErr: true},
		{name: "luhn valid", tool: "Luhn: validate", input: "123455", want: "valid (check digit: 5)"},
		{name: "luhn invalid", tool: "Luhn: validate", input: "123456", want: "invalid"},
		{name: "luhn validate empty", tool: "Luhn: validate", wantErr: true},
		{name: "eid valid", tool: "EID: validate", input: "89049032005008882600331335531462", want: "valid (check digits: 62)"},
		{name: "eid invalid", tool: "EID: validate", input: "89049032005008882600331335531400", want: "invalid"},
		{name: "eid empty", tool: "EID: validate", want: "invalid"},
		{name: "eid prefix too long", tool: "EID: generate", input: "8904903200500888260033133553146", wantErr: true},
		{name: "imsi swap", tool: "IMSI swap", input: "204040000358618", want: "082940400000536881"},
		{name: "imsi reverse", tool: "IMSI swap", input: "082940400000536881", want: "204040000358618"},
		{name: "imsi wrong length", tool: "IMSI swap", input: "123", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := findTool(t, tt.tool).run(toolInput{text: tt.input})
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRunPassword(t *testing.T) {
	tests := []struct {
		name    string
		in      toolInput
		wantLen int
		wantErr bool
	}{
		{name: "digits only", in: toolInput{text: "20", digits: true}, wantLen: 20},
		{name: "empty length", in: toolInput{digits: true}, wantErr: true},
		{name: "zero length", in: toolInput{text: "0", digits: true}, wantErr: true},
		{name: "too long", in: toolInput{text: "1025", digits: true}, wantErr: true},
		{name: "no character types", in: toolInput{text: "8"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := runPassword(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if len(got) != tt.wantLen {
				t.Errorf("len = %d, want %d", len(got), tt.wantLen)
			}
			if got != "" && !isDigits(got) {
				t.Errorf("got %q, want digits only", got)
			}
		})
	}
}
