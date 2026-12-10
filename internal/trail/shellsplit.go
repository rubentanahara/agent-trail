package trail

import "strings"

type shellSplitter struct {
	segments [][]string
	stages   []string
	current  strings.Builder
	quote    byte
	depth    int
}

func shellSegments(command string) [][]string {
	s := &shellSplitter{}
	for i := 0; i < len(command); i++ {
		i += s.consume(command, i)
	}
	s.endSegment()
	return s.segments
}

func (s *shellSplitter) consume(command string, i int) int {
	c := command[i]
	next := byte(0)
	if i+1 < len(command) {
		next = command[i+1]
	}
	switch {
	case c == '\\' && s.quote != '\'' && next != 0:
		s.current.WriteByte(c)
		s.current.WriteByte(next)
		return 1
	case s.quote != 0:
		if c == s.quote {
			s.quote = 0
		}
	case c == '\'' || c == '"':
		s.quote = c
	case c == '$' && next == '(':
		s.depth++
	case c == ')' && s.depth > 0:
		s.depth--
	case s.depth > 0:
	case (c == '&' || c == '|') && next == c:
		s.endSegment()
		return 1
	case c == '&' && (next == '>' || (i > 0 && (command[i-1] == '>' || command[i-1] == '<'))):
	case c == ';' || c == '\n' || c == '&':
		s.endSegment()
		return 0
	case c == '|':
		s.endStage()
		return 0
	}
	s.current.WriteByte(c)
	return 0
}

func (s *shellSplitter) endStage() {
	s.stages = append(s.stages, s.current.String())
	s.current.Reset()
}

func (s *shellSplitter) endSegment() {
	s.endStage()
	if strings.TrimSpace(strings.Join(s.stages, "")) != "" {
		s.segments = append(s.segments, s.stages)
	}
	s.stages = nil
}
